package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Game modes. Levels cycle through the first eight; the ninth stands alone.
const (
	SwitchOn = iota
	BigOrder
	LongHaul
	Countdown
	HighTide
	Garden
	Tune
	BeatSysop
	MarbleMode
)

const (
	PerRound  = 8
	MaxLevels = 64
)

type modeInfo struct{ Level, Mode, Short string }

var modes = []modeInfo{
	{"Switchboard", "Switch On", "Light every square"},
	{"Sweet Shop", "Big Order", "Collect what is asked"},
	{"Glass Alley", "Long Haul", "Score before swaps end"},
	{"Launch Pad", "Countdown", "Race the clock"},
	{"Low Tide", "High Tide", "Hold back the water"},
	{"Back Forty", "Garden Gauntlet", "Pull every weed"},
	{"Jam Session", "Follow the Tune", "Match in order"},
	{"Sports Session", "Beat the Sysop", "Take turns, outscore"},
	{"Marble Mode", "Marble Mode", "Play until no swap is left"},
}

type Game struct {
	Board
	Mode, Level, Round int

	Score, MatchPts, ChainPts, Bonus int
	BestChain, Cleared, Used         int
	Moves, StartMoves                int // moves left, where the mode has them

	Lit     [Rows][Cols]bool
	Order   [3]struct{ Kind, Have, Want int }
	Goal    int
	Left    time.Duration // Countdown
	Water   int
	RiseIn  int
	Weeds   int
	Pulled  int
	Notes   []int8
	NoteAt  int
	Streak  int
	TopRun  int
	CPU     int
	Rounds  int
	CPUTurn bool

	Splashed  bool // the last move pushed the water down
	Over, Won bool
	Msg       string
	view      View
}

// View is told about each stage of a move so it can draw and play sounds.
// A nil view plays the game silently, which the tests use.
type View interface {
	Swapped(a, b Pt, ok bool)
	Cleared(g *Game, st *Step, chain int, inTune bool)
	Fell(more bool)
	Changed()
}

func rise(int) int {
	return 2 // every second move; later rounds start with deeper water
}

func NewGame(level int, seed int64) *Game {
	g := &Game{Level: level}
	g.rng = rand.New(rand.NewSource(seed))
	if level <= 0 {
		g.Mode = MarbleMode
	} else {
		g.Mode, g.Round = (level-1)%PerRound, (level-1)/PerRound
	}
	r := g.Round
	g.Powers = g.Mode != LongHaul && g.Mode != MarbleMode
	g.Fill()
	switch g.Mode {
	case SwitchOn:
		g.Moves = 54 - r
	case BigOrder:
		ks := g.rng.Perm(6)
		for i := range g.Order {
			g.Order[i].Kind, g.Order[i].Want = ks[i], 17+3*r/2-3*i
		}
		g.Moves = 24
	case LongHaul:
		g.Goal = 4000 + 1500*r
	case Countdown:
		g.Left = 90 * time.Second
		g.Goal = 3000 + 300*r
	case HighTide:
		g.Moves = 20 + 2*r
		g.Water, g.RiseIn = 2+r/2, rise(r)
	case Garden:
		g.Moves = 28
		for g.Weeds < 8+r {
			g.sprout()
		}
		if len(g.Board.Moves()) == 0 {
			g.Shuffle()
		}
	case Tune:
		g.Moves = 26
		last := int8(-1)
		for len(g.Notes) < 12+r/2 {
			if k := int8(g.rng.Intn(6)); k != last {
				g.Notes = append(g.Notes, k)
				last = k
			}
		}
	case BeatSysop:
		g.Rounds = 10
	}
	g.StartMoves = g.Moves
	return g
}

// sprout grows one weed, beside another weed when there is one.
func (g *Game) sprout() {
	var near, any []Pt
	g.each(func(p Pt, c Cell) {
		if c.K >= 6 {
			return
		}
		any = append(any, p)
		for _, q := range []Pt{{p.X + 1, p.Y}, {p.X - 1, p.Y}, {p.X, p.Y + 1}, {p.X, p.Y - 1}} {
			if in(q) && g.at(q).K == Weed {
				near = append(near, p)
				return
			}
		}
	})
	if len(near) == 0 || g.rng.Intn(3) == 0 {
		near = any
	}
	if len(near) == 0 {
		return
	}
	*g.at(near[g.rng.Intn(len(near))]) = Cell{K: Weed}
	g.Weeds++
}

// Play makes one move. It returns false if the swap was not allowed.
func (g *Game) Play(a, b Pt) bool {
	if g.Over || !in(a) || !in(b) || !adjacent(a, b) {
		return false
	}
	if g.at(a).K >= Empty || g.at(b).K >= Empty {
		return false
	}
	ok := g.Valid(a, b)
	g.swap(a, b)
	if g.view != nil {
		g.view.Swapped(a, b, ok)
	}
	if !ok {
		g.swap(a, b)
		return false
	}
	g.Used++
	g.Splashed = false
	g.Msg = ""
	pulled, splash, big, tuned := 0, false, false, false
	swapped := []Pt{a, b}
	for chain := 1; ; chain++ {
		var st *Step
		if chain == 1 {
			st = g.Special(a, b)
		}
		if st == nil {
			st = g.Match(swapped)
		}
		if st == nil {
			break
		}
		swapped = nil
		if chain > g.BestChain {
			g.BestChain = chain
		}
		g.Cleared += len(st.Cleared) - st.Weeds
		pts := 10 * len(st.Cleared)
		if st.Longest >= 4 {
			pts += 40 * (st.Longest - 3)
			big = true
			if g.Mode == Countdown {
				g.Left += 3 * time.Second
				if g.Left > 90*time.Second {
					g.Left = 90 * time.Second
				}
			}
		}
		pts += 30 * st.Blasts
		inTune := false
		switch g.Mode {
		case SwitchOn:
			for _, p := range st.Cleared {
				g.Lit[p.Y][p.X] = true
			}
		case BigOrder:
			for i := range g.Order {
				o := &g.Order[i]
				o.Have += st.Counts[o.Kind]
				if o.Have > o.Want {
					o.Have = o.Want
				}
			}
		case HighTide:
			for _, p := range st.Cleared {
				if p.Y == Rows-g.Water { // the match must reach the surface row
					splash = true
				}
			}
		case Garden:
			g.Weeds -= st.Weeds
			g.Pulled += st.Weeds
			pulled += st.Weeds
			pts += 50 * st.Weeds
		case Tune:
			for again := true; again && g.NoteAt < len(g.Notes); {
				again = false
				for i, k := range st.Kinds {
					if k == g.Notes[g.NoteAt] {
						g.NoteAt++
						g.Streak++
						inTune, tuned, again = true, true, true
						st.Kinds = append(st.Kinds[:i:i], st.Kinds[i+1:]...)
						break
					}
				}
			}
			if g.Streak > g.TopRun {
				g.TopRun = g.Streak
			}
			if inTune {
				pts *= 3
			}
		}
		total := pts * chain
		if g.CPUTurn {
			g.CPU += total
		} else {
			g.Score += total
			g.MatchPts += pts
			g.ChainPts += total - pts
		}
		if chain > 1 {
			g.Msg = fmt.Sprintf("Chain x%d!  +%d", chain, total)
		} else {
			g.Msg = fmt.Sprintf("+%d", total)
		}
		if g.view != nil {
			g.view.Cleared(g, st, chain, inTune)
		}
		for g.Fall() {
			if g.view != nil {
				g.view.Fell(true)
			}
		}
		if g.view != nil {
			g.view.Fell(false)
		}
	}
	g.after(pulled, splash, big, tuned)
	if g.view != nil {
		g.view.Changed()
	}
	return true
}

func (g *Game) after(pulled int, splash, big, tuned bool) {
	if g.StartMoves > 0 {
		g.Moves--
	}
	win := false
	switch g.Mode {
	case SwitchOn:
		win = g.LitCount() == Rows*Cols
	case BigOrder:
		win = true
		for _, o := range g.Order {
			win = win && o.Have >= o.Want
		}
	case LongHaul, Countdown:
		win = g.Score >= g.Goal
	case HighTide:
		if splash && g.Water > 0 {
			g.Water--
			g.Splashed = true
			g.Msg = "Splash! Water pushed down."
		}
		if g.RiseIn--; g.RiseIn <= 0 {
			g.Water++
			g.RiseIn = rise(g.Round)
		}
		if g.Water >= Rows {
			g.Over = true
			return
		}
		win = g.Moves <= 0
	case Garden:
		win = g.Weeds <= 0
		if !win && pulled == 0 {
			g.sprout()
			g.Msg = "Another weed came up."
		}
	case Tune:
		win = g.NoteAt >= len(g.Notes)
		if !tuned {
			g.Streak = 0
		}
	case BeatSysop:
		if big {
			g.Msg = "Big match! Go again."
		} else if g.CPUTurn {
			g.CPUTurn = false
			g.Rounds--
		} else {
			g.CPUTurn = true
		}
		if g.Rounds <= 0 {
			g.Over, g.Won = true, g.Score > g.CPU
			return
		}
	}
	if win {
		g.Over, g.Won = true, true
		g.Bonus = 100 * g.Moves
		if g.Mode == HighTide {
			g.Bonus = 150 * (Rows - g.Water)
		}
		if g.Mode == Countdown {
			g.Bonus = 20 * int(g.Left/time.Second)
		}
		g.Score += g.Bonus
		return
	}
	if g.StartMoves > 0 && g.Moves <= 0 {
		g.Over = true
		return
	}
	if len(g.Board.Moves()) == 0 {
		if g.Mode == LongHaul || g.Mode == MarbleMode {
			g.Over = true
			return
		}
		g.Shuffle()
		g.Msg = "No swaps left - shuffled!"
	}
}

// Tick runs the Countdown clock.
func (g *Game) Tick(d time.Duration) {
	if g.Mode != Countdown || g.Over {
		return
	}
	if g.Left -= d; g.Left <= 0 {
		g.Left, g.Over = 0, true
	}
}

func (g *Game) LitCount() int {
	n := 0
	for _, r := range g.Lit {
		for _, v := range r {
			if v {
				n++
			}
		}
	}
	return n
}

// Stars rates a win from one to three.
func (g *Game) Stars() int {
	f := 0.0
	switch g.Mode {
	case HighTide:
		f = 0.6 - float64(g.Water)*0.12
	case Countdown:
		f = g.Left.Seconds() / 90
	case LongHaul:
		f = float64(len(g.Board.Moves())) / 25
	case BeatSysop:
		f = float64(g.Score-g.CPU) / float64(g.Score+1)
	default:
		f = float64(g.Moves) / float64(g.StartMoves)
	}
	switch {
	case f >= 0.35:
		return 3
	case f >= 0.15:
		return 2
	}
	return 1
}

// progress is a rough measure of how well things are going, used by the bots.
func (g *Game) progress() float64 {
	switch g.Mode {
	case SwitchOn:
		return float64(g.LitCount())*100 + float64(g.Score)/100
	case BigOrder:
		n := 0
		for _, o := range g.Order {
			n += o.Have
		}
		return float64(n)*100 + float64(g.Score)/100
	case HighTide:
		return -float64(g.Water)*1000 + float64(g.Score)/100
	case Garden:
		return -float64(g.Weeds)*1000 + float64(g.Score)/100
	case Tune:
		return float64(g.NoteAt)*1000 + float64(g.Score)/100
	}
	return float64(g.Score + g.CPU)
}

func (g *Game) clone(seed int64) *Game {
	c := *g
	c.view = nil
	c.rng = rand.New(rand.NewSource(seed))
	return &c
}

// BestMove looks one move ahead.
func (g *Game) BestMove() (Move, bool) {
	ms := g.Board.Moves()
	if len(ms) == 0 {
		return Move{}, false
	}
	best, top := ms[0], -1e18
	for _, m := range ms {
		c := g.clone(1)
		c.Play(m.A, m.B)
		if v := c.progress(); v > top {
			best, top = m, v
		}
	}
	return best, true
}

// CPUMove is the computer sysop's choice: sharper in later rounds.
func (g *Game) CPUMove() Move {
	ms := g.Board.Moves()
	if g.rng.Float64() < 0.30+0.08*float64(g.Round) {
		if m, ok := g.BestMove(); ok {
			return m
		}
	}
	return ms[g.rng.Intn(len(ms))]
}
