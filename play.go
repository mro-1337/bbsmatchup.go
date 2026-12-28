package main

import (
	"fmt"
	"strings"
	"time"
)

// table is one game in progress, drawn on the screen.
type table struct {
	*App
	g      *Game
	set    int
	shown  [Rows][Cols]int
	frames map[Pt]int
	cur    Pt
	sel    *Pt
	drag   *Pt
	hint   []Pt
	best   int
	noted  int
}

func (b *table) code(p Pt) int {
	row := 0
	if b.g.Lit[p.Y][p.X] {
		row = 3
	}
	edge := 0
	if b.g.Mode == HighTide && p.Y >= Rows-b.g.Water {
		row = 6
		if p.Y == Rows-b.g.Water {
			edge = 1000
		}
	}
	c := *b.g.at(p)
	switch {
	case c.K == Weed:
		return tWeed
	case c.K < 6:
		return (row+int(c.P))*9 + int(c.K) + edge
	}
	return row*9 + int(c.K) + edge
}

func (b *table) tile(p Pt, code int) {
	x, y := BoardX+p.X*TileS, BoardY+p.Y*TileS
	b.App.g.Tile(code%1000, x, y)
	if code >= 1000 {
		b.App.g.Bar(x, y, TileS, 3, Cyan)
	}
	b.shown[p.Y][p.X] = code
}

// refresh redraws squares that changed, and the cursor outlines.
func (b *table) refresh(want map[Pt]int) {
	for y := 0; y < Rows; y++ {
		for x := 0; x < Cols; x++ {
			p := Pt{x, y}
			c := b.code(p)
			f, on := want[p]
			g, was := b.frames[p]
			if c == b.shown[y][x] && on == was && f == g {
				continue
			}
			if c != b.shown[y][x] || was {
				b.tile(p, c)
			}
			if on {
				b.App.g.Frame(BoardX+x*TileS, BoardY+y*TileS, f)
			}
		}
	}
	b.frames = want
}

func (b *table) marks() map[Pt]int {
	m := map[Pt]int{}
	for _, p := range b.hint {
		m[p] = Cyan
	}
	m[b.cur] = White
	if b.sel != nil {
		m[*b.sel] = Yellow
	}
	return m
}

func (b *table) pause(ms int) {
	b.t.Flush()
	if b.t.gone {
		panic(quit{KGone})
	}
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

// ---- View: called by the rules as a move plays out ----

func (b *table) Swapped(p, q Pt, ok bool) {
	b.hint = nil
	b.refresh(nil)
	if ok {
		b.snd.Play("move")
	} else {
		b.snd.Play("bad")
	}
	b.pause(140)
}

func (b *table) Cleared(g *Game, st *Step, chain int, inTune bool) {
	for _, p := range st.Cleared {
		c := tPop
		if g.Lit[p.Y][p.X] {
			c = tPopLit
		}
		b.tile(p, c)
	}
	switch {
	case inTune:
		b.snd.Tune(g.Notes[g.NoteAt-1])
	case st.Weeds > 0:
		b.snd.Play("weed")
	case st.Blasts > 0:
		b.snd.Play("blast")
	case st.Made > 0:
		b.snd.Play("power")
	default:
		b.snd.Match(chain)
	}
	b.hud()
	b.pause(150)
}

func (b *table) Fell(more bool) {
	if more && !b.App.g.Fast() {
		return
	}
	b.refresh(nil)
	if more {
		b.pause(45)
	} else {
		b.pause(70)
	}
}

func (b *table) Changed() {
	b.refresh(nil)
	b.hud()
	if b.g.Splashed {
		b.snd.Play("splash")
	}
}

// ---- side panel ----

const (
	pc = 52 // panel column
	pw = 26
)

func (b *table) row(r int, name, val string, fg int) {
	b.text(pc+1, r, Soft, name)
	b.text(pc+13, r, fg, fmt.Sprintf("%12s", val))
}

func (b *table) bar(r int, f float64, fg int) {
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	n := int(f*24 + 0.5)
	b.text(pc+1, r, fg, strings.Repeat("█", n))
	b.text(pc+1+n, r, Slate, strings.Repeat("░", 24-n)+"")
	// the split between the two parts moves, so forget what was there
	for i := 1; i <= 25; i++ {
		if i != 1 && i != 1+n {
			delete(b.txt, r*100+pc+i)
		}
	}
}

var goals = [][2]string{
	{"Light every square before", "your moves run out."},
	{"Fill all three orders", "before your moves run out."},
	{"Reach the goal before no", "swaps are left."},
	{"Reach the goal in time.", "Match 4+ adds 3 seconds."},
	{"Match in the top water row", "to push it back down."},
	{"Match beside a weed. Miss", "a turn and one sprouts."},
	{"Match the framed icon.", "In tune scores triple."},
	{"Take turns. Match 4+ to go", "again. Most points wins."},
	{"Every swap must match.", "Play until none are left."},
}

func (b *table) hud() {
	g := b.g
	b.row(4, "Score", comma(g.Score), Gold)
	b.row(5, "Your best", comma(b.best), Pale)
	if g.StartMoves > 0 {
		fg := Gold
		if g.Moves <= 5 {
			fg = Red
		}
		n := "Moves left"
		if g.Mode == HighTide {
			n = "Hold out for"
		}
		b.row(6, n, fmt.Sprint(g.Moves), fg)
	}
	switch g.Mode {
	case SwitchOn:
		n := g.LitCount()
		b.row(8, "Squares lit", fmt.Sprintf("%d of %d", n, Rows*Cols), Pale)
		b.bar(9, float64(n)/(Rows*Cols), Green)
	case BigOrder:
		for i, o := range g.Order {
			s, fg := fmt.Sprintf("%d/%d", o.Have, o.Want), Pale
			if o.Have >= o.Want {
				s, fg = "done", Green
			}
			b.center(pc+1+8*i, 8, 11, fg, s)
		}
	case LongHaul:
		b.row(7, "Goal", comma(g.Goal), Pale)
		b.bar(8, float64(g.Score)/float64(g.Goal), Green)
		b.row(10, "Swaps open", fmt.Sprint(len(g.Board.Moves())), Pale)
		b.row(11, "Best chain", fmt.Sprintf("x%d", g.BestChain), Pale)
	case Countdown:
		b.clock()
		b.row(9, "Goal", comma(g.Goal), Pale)
		b.bar(10, float64(g.Score)/float64(g.Goal), Green)
	case HighTide:
		b.row(8, "Water", fmt.Sprintf("%d of %d", g.Water, Rows), Pale)
		b.bar(9, float64(g.Water)/Rows, Cyan)
		b.row(11, "Rises in", fmt.Sprintf("%d", g.RiseIn), Pale)
	case Garden:
		b.row(8, "Weeds left", fmt.Sprint(g.Weeds), Gold)
		b.row(9, "Weeds pulled", fmt.Sprint(g.Pulled), Pale)
	case Tune:
		if b.noted != g.NoteAt {
			b.noted = g.NoteAt
			for i := 0; i < 4; i++ {
				x, k := (pc+1+6*i)*8, tEmpty
				if g.NoteAt+i < len(g.Notes) {
					k = int(g.Notes[g.NoteAt+i])
				}
				b.App.g.Tile(k, x, 8*16)
				if i == 0 && k != tEmpty {
					b.App.g.Frame(x, 8*16, Yellow)
				}
			}
		}
		b.row(11, "Notes", fmt.Sprintf("%d of %d", g.NoteAt, len(g.Notes)), Pale)
	case BeatSysop:
		hi := float64(max(g.Score, g.CPU, 1500))
		b.row(7, "You", comma(g.Score), Green)
		b.bar(8, float64(g.Score)/hi, Green)
		b.row(9, "Computer", comma(g.CPU), Red)
		b.bar(10, float64(g.CPU)/hi, Red)
		who := "yours"
		if g.CPUTurn {
			who = "computer"
		}
		b.row(11, "Turn", who, Pale)
		b.row(12, "Rounds left", fmt.Sprint(g.Rounds), Pale)
	case MarbleMode:
		b.row(8, "Cleared", comma(g.Cleared), Pale)
		b.row(9, "Best chain", fmt.Sprintf("x%d", g.BestChain), Pale)
		b.row(10, "Swaps open", fmt.Sprint(len(g.Board.Moves())), Pale)
	}
	b.say(g.Msg)
}

func max(v ...int) int {
	m := v[0]
	for _, x := range v {
		if x > m {
			m = x
		}
	}
	return m
}

func (b *table) say(s string) { b.center(pc, pw, 15, Gold, s) }

func (b *table) clock() {
	s := int((b.g.Left + time.Second - 1) / time.Second)
	fg := Gold
	if s <= 10 {
		fg = Red
	}
	b.row(6, "Time", fmt.Sprintf("%d:%02d", s/60, s%60), fg)
	b.bar(7, float64(s)/90, fg)
}

// draw paints the whole game from scratch.
func (b *table) draw() {
	g := b.g
	b.set = g.Mode
	if g.Mode == MarbleMode {
		b.set = 2 // marbles
	} else if b.p.Icons > 0 {
		b.set = b.p.Icons - 1
	}
	s := sets[b.set]
	b.screen(s.File)
	for y := range b.shown {
		for x := range b.shown[y] {
			b.shown[y][x] = -1
		}
	}
	b.frames, b.noted = nil, -1
	title := "Marble Mode"
	if g.Level > 0 {
		title = fmt.Sprintf("Level %d: %s", g.Level, modes[g.Mode].Level)
		if g.Round > 0 {
			title += fmt.Sprintf(" (round %d)", g.Round+1)
		}
	}
	b.text(1, 0, Gold, "BBS MATCH UP")
	b.text(15, 0, Pale, title)
	if m := b.minutes(); m != "" {
		b.text(78-len(m), 0, Dim, m)
	}
	b.center(pc, pw, 2, Gold, strings.ToUpper(modes[g.Mode].Mode))
	if g.Mode == BigOrder {
		for i, o := range g.Order {
			b.App.g.Tile(o.Kind, (pc+2+8*i)*8, 8*16)
		}
	}
	for i, l := range goals[g.Mode] {
		b.center(pc, pw, 13+i, Soft, l)
	}
	if g.Powers {
		for i, l := range [][2]string{{s.Line, "row/column"}, {s.Wild, "one kind"}, {s.Burst, "3x3 block"}} {
			b.text(pc+1, 16+i, Dim, pad(l[0], 13)+fmt.Sprintf("%11s", l[1]))
		}
	}
	b.text(pc+1, 19, Gold, "Arrows")
	b.text(pc+7, 19, Pale, " move")
	b.text(pc+14, 19, Gold, "Space")
	b.text(pc+19, 19, Pale, " pick")
	b.button(pc+1, 20, 'h', "H", " hint")
	if g.Mode != MarbleMode {
		b.button(pc+1, 21, 'i', "I", " icons")
	}
	b.button(pc+1, 22, 'q', "Q", " quit")
	b.switches(pc+14, 20, pc+14, 21)
	b.refresh(b.marks())
	b.hud()
}

func (b *table) try(p, q Pt) {
	b.sel, b.drag = nil, nil
	b.cur = q
	if !in(q) {
		b.cur = p
		return
	}
	if !b.g.Play(p, q) {
		b.cur = p
		b.say("No match there.")
	}
}

// boardAt finds the square under the mouse.
func boardAt(e Event) (Pt, bool) {
	x, y := e.X-BoardX, e.Y-BoardY
	if x < 0 || y < 0 {
		return Pt{}, false
	}
	p := Pt{x / TileS, y / TileS}
	return p, in(p)
}

// loop plays until the game ends. It returns false if the caller quit.
func (b *table) loop() bool {
	g := b.g
	b.say("Your move!")
	for !g.Over {
		if g.CPUTurn {
			b.computer()
			continue
		}
		b.refresh(b.marks())
		var wait time.Duration
		if g.Mode == Countdown {
			if wait = g.Left % time.Second; wait < 20*time.Millisecond {
				wait += time.Second
			}
		}
		start := time.Now()
		e := b.next(wait)
		if g.Mode == Countdown {
			g.Tick(time.Since(start))
			b.clock()
			if g.Left <= 10*time.Second && e.Key == KTick {
				b.snd.Play("tick")
			}
			if g.Over {
				break
			}
		}
		k := e.Key
		if k == KMouse {
			p, on := boardAt(e)
			switch {
			case e.Act == MDown && e.Btn == 0 && on:
				b.hint = nil
				if b.sel != nil && adjacent(*b.sel, p) {
					b.try(*b.sel, p)
				} else if b.sel != nil && *b.sel == p {
					b.sel = nil
				} else if g.at(p).K < Empty {
					b.sel, b.drag, b.cur = &p, &p, p
				}
				continue
			case e.Act == MMove && on && b.drag != nil && p != *b.drag:
				if d := *b.drag; adjacent(d, p) {
					b.try(d, p)
				}
				b.drag = nil
				continue
			case e.Act == MUp:
				b.drag = nil
				continue
			}
			k = b.click(e)
		}
		var d Pt
		switch k {
		case KUp:
			d.Y = -1
		case KDown:
			d.Y = 1
		case KLeft:
			d.X = -1
		case KRight:
			d.X = 1
		case ' ', 13:
			b.hint = nil
			if b.sel != nil {
				b.sel = nil
			} else if g.at(b.cur).K < Empty {
				p := b.cur
				b.sel = &p
			}
		case 27:
			b.sel, b.hint = nil, nil
		case 'h':
			if m, ok := g.BestMove(); ok {
				b.hint = []Pt{m.A, m.B}
				b.say("Try swapping these.")
			}
		case 'm':
			b.music()
			b.switches(pc+14, 20, pc+14, 21)
		case 's':
			b.effects()
			b.switches(pc+14, 20, pc+14, 21)
		case 'i':
			if g.Mode != MarbleMode {
				b.icons(b.set)
				b.draw()
			}
		case 'q':
			b.say("Quit this game? (Y/N)")
			n := len(b.hot)
			b.hot = append(b.hot, zone{pc, 15, pw, 1, 'y'})
			yes := b.key()
			b.hot = b.hot[:n]
			if yes == 'y' {
				return false
			}
			b.say("")
		}
		if d != (Pt{}) {
			p := Pt{b.cur.X + d.X, b.cur.Y + d.Y}
			if b.sel != nil {
				b.try(*b.sel, p)
			} else if in(p) {
				b.cur = p
			}
		}
	}
	return true
}

func (b *table) computer() {
	b.say("Computer is thinking...")
	b.refresh(nil)
	b.pause(500)
	m := b.g.CPUMove()
	b.snd.Play("cpu")
	b.refresh(map[Pt]int{m.A: Cyan, m.B: Cyan})
	b.pause(600)
	b.g.Play(m.A, m.B)
}

// play runs a level, or Marble Mode when level is 0, until the caller stops.
func (a *App) play(level int) {
	for {
		b := &table{App: a, g: NewGame(level, a.seeds.Int63()), cur: Pt{3, 3}}
		b.g.view = b
		if level == 0 {
			b.best = a.p.Marble
		} else if level <= len(a.p.Best) {
			b.best = a.p.Best[level-1]
		}
		if !b.run() {
			return
		}
		switch a.result(b.g, b.best) {
		case 'n':
			level++
		case 'r':
		case 'l':
			a.levels()
			return
		default:
			return
		}
	}
}

// run plays one game and saves the result, even if the caller drops off.
func (b *table) run() (done bool) {
	defer func() {
		b.g.view = nil
		g := b.g
		if g.Level == 0 && g.Score > 0 {
			b.save(func(q *Player) {
				if g.Score > q.Marble {
					q.Marble = g.Score
				}
			})
		} else if g.Won {
			b.save(func(q *Player) { recordLevel(q, g.Level, g.Score, g.Stars(), true) })
		}
	}()
	b.snd.Music(musicNames[b.g.Mode+1]) // loads before a Countdown can start
	b.draw()
	if !b.loop() {
		return b.g.Level == 0 && b.g.Score > 0 // still show a Marble Mode score
	}
	b.refresh(nil)
	b.hud()
	b.pause(900)
	return true
}

func (a *App) result(g *Game, best int) int {
	beat := g.Score > best
	good := g.Won || g.Level == 0 && beat
	a.snd.Music("") // leave room for the jingle
	if good {
		a.screen("win")
		if beat {
			a.snd.Play("high")
		} else {
			a.snd.Play("win")
		}
	} else {
		a.screen("lose")
		a.snd.Play("lose")
	}
	row := func(r int, n string, v string, fg int) {
		a.text(4, r, Soft, n)
		a.text(20, r, fg, fmt.Sprintf("%16s", v))
	}
	title, sub := "Marble Mode", "No swaps left on the board."
	if g.Level > 0 {
		title = fmt.Sprintf("Level %d: %s", g.Level, modes[g.Mode].Level)
		sub = "Level cleared!"
		if !g.Won {
			sub = [...]string{"Out of moves.", "Out of moves.", "No swaps left.", "Out of time.", "The water got in.", "Out of moves.", "Out of moves.", "The computer won."}[g.Mode]
		}
	} else if !g.Over {
		sub = "Game stopped."
	}
	a.text(4, 7, Gold, title)
	fg := Red
	if good {
		fg = Green
	}
	a.text(4, 8, fg, sub)
	if g.Won {
		a.text(20, 8, Yellow, fmt.Sprintf("%16s", "Rating "+stars(g.Stars())))
	}
	row(10, "Matches", comma(g.MatchPts), Pale)
	row(11, "Chains", comma(g.ChainPts), Pale)
	row(12, "Bonus", comma(g.Bonus), Pale)
	row(13, "Total", comma(g.Score), Gold)
	if g.Mode == BeatSysop {
		row(14, "Computer", comma(g.CPU), Red)
	}
	switch {
	case good && beat && best > 0:
		a.text(4, 16, Green, "A new personal best!")
	case good && beat:
		a.text(4, 16, Green, "Your first score here!")
	case best > 0:
		a.text(4, 16, Dim, "Your best is "+comma(best))
	}
	lv, mb := a.st.Top()
	l, name := lv, "TOP TEN - LEVELS"
	if g.Level == 0 {
		l, name = mb, "TOP TEN - MARBLE MODE"
	}
	a.center(41, 37, 3, Gold, name)
	a.top10(43, 5, 34, l)
	for i, s := range l {
		if key(s.Name) == key(a.p.Name) {
			a.text(43, 18, Green, fmt.Sprintf("You are number %d of the top ten.", i+1))
		}
	}
	c := 4
	next := g.Won && g.Level > 0 && g.Level < MaxLevels
	if next {
		a.button(c, 19, 'n', "[N]", "ext")
		c += 9
	}
	a.button(c, 19, 'r', "[R]", "etry")
	c += 10
	if g.Level > 0 {
		a.button(c, 19, 'l', "[L]", "ist")
		c += 9
	}
	a.button(4, 21, 27, "[Esc]", " back")
	for {
		switch k := a.key(); k {
		case 'n', 13, ' ':
			if next {
				return 'n'
			}
			if k != 'n' {
				return 'r'
			}
		case 'r':
			return k
		case 'l':
			if g.Level > 0 {
				return k
			}
		case 27, 'q':
			return 27
		}
	}
}
