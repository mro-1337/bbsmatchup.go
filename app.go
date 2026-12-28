package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

type quit struct{ why int } // unwinds to main when the caller leaves

type zone struct{ c, r, w, h, key int }

type App struct {
	t     *Term
	g     Gfx
	all   []Gfx // every graphics mode this caller could use
	snd   *Sound
	st    *Store
	p     *Player
	hot   []zone
	txt   map[int]string
	seeds *rand.Rand
	node  int
}

func (a *App) screen(name string) {
	a.hot = nil
	a.txt = map[int]string{}
	a.g.Screen(name)
}

// text skips anything already on the screen.
func (a *App) text(c, r, fg int, s string) {
	k, v := r*100+c, fmt.Sprint(fg, ":", s)
	if a.txt[k] == v {
		return
	}
	a.txt[k] = v
	a.g.Text(c, r, fg, s)
}

func (a *App) center(c, w, r, fg int, s string) {
	n := runes(s)
	if n > w {
		s, n = clip(s, w), w
	}
	a.text(c, r, fg, strings.Repeat(" ", (w-n)/2)+s+strings.Repeat(" ", w-n-(w-n)/2))
}

func pad(s string, n int) string {
	s = clip(s, n)
	return s + strings.Repeat(" ", n-runes(s))
}

// button draws "[P]lay" and makes it clickable.
func (a *App) button(c, r, key int, label, rest string) {
	a.text(c, r, Gold, label)
	a.text(c+runes(label), r, Pale, rest)
	a.hot = append(a.hot, zone{c, r, runes(label + rest), 1, key})
}

func (a *App) save(f func(q *Player)) { a.st.Update(a.p, f) }

func (a *App) next(wait time.Duration) Event {
	e := a.t.Next(wait)
	switch e.Key {
	case KGone, KIdle, KTime:
		panic(quit{e.Key})
	}
	if e.Key >= 'A' && e.Key <= 'Z' {
		e.Key += 32
	}
	return e
}

// key waits for a key, turning clicks on buttons into their keys.
func (a *App) key() int {
	for {
		e := a.next(0)
		if e.Key != KMouse {
			return e.Key
		}
		if k := a.click(e); k != 0 {
			return k
		}
	}
}

func (a *App) click(e Event) int {
	if e.Act != MDown {
		return 0
	}
	if e.Btn == 2 {
		return 27
	}
	if e.Btn != 0 {
		return 0
	}
	c, r := e.X/8, e.Y/16
	for i := len(a.hot) - 1; i >= 0; i-- {
		z := a.hot[i]
		if c >= z.c && c < z.c+z.w && r >= z.r && r < z.r+z.h {
			return z.key
		}
	}
	return 0
}

func (a *App) minutes() string {
	if a.t.deadline.IsZero() {
		return ""
	}
	return fmt.Sprintf("%d min left", int(time.Until(a.t.deadline)/time.Minute))
}

// ---- menus ----

func (a *App) Run() {
	for first := true; ; first = false {
		a.screen("title")
		a.center(19, 42, 8, Pale, "Match three. Bring the board online.")
		a.button(24, 10, 'p', "[P]", "lay")
		a.button(24, 11, 'l', "[L]", "evel list")
		a.button(24, 12, 'i', "[I]", "cons")
		a.button(43, 10, 'h', "[H]", "igh scores")
		a.button(43, 11, 'r', "[R]", "ules")
		a.button(43, 12, 'q', "[Q]", "uit")
		who := "Welcome, " + clip(a.p.Name, 24)
		if a.node > 0 {
			who += fmt.Sprintf("   Node %d", a.node)
		}
		if m := a.minutes(); m != "" {
			who += "   " + m
		}
		a.center(14, 52, 22, Pale, who)
		a.center(19, 42, 9, Dim, "Version "+version)
		if len(a.all) > 1 {
			a.button(24, 13, 'g', "G", " graphics:"+a.g.Name())
		}
		a.switches(24, 14, 43, 14)
		if first {
			a.t.told = true // the title is up, so load quietly behind it
		}
		a.snd.Music("title")
		a.snd.Prepare()
	menu:
		for {
			switch a.key() {
			case 'p', 13, ' ':
				a.pick()
				break menu
			case 'l':
				a.levels()
				break menu
			case 'i':
				a.icons(0)
				break menu
			case 'h':
				a.scores()
				break menu
			case 'r':
				a.rules()
				break menu
			case 's':
				a.effects()
				a.switches(24, 14, 43, 14)
			case 'm':
				a.music()
				a.switches(24, 14, 43, 14)
			case 'g':
				a.nextGfx()
				break menu
			case 'q', 27:
				return
			}
		}
	}
}

// nextGfx tries another way of drawing, for terminals that claim to support
// pictures but show a blank screen.
func (a *App) nextGfx() {
	for i, g := range a.all {
		if g == a.g {
			a.g = a.all[(i+1)%len(a.all)]
			return
		}
	}
}

// effects and music flip their own switch and remember it.
func (a *App) effects() {
	a.snd.Mute = !a.snd.Mute
	a.save(func(q *Player) { q.Mute = a.snd.Mute })
	a.snd.Play("power")
}

func (a *App) music() {
	a.snd.NoMusic = !a.snd.NoMusic
	a.save(func(q *Player) { q.NoMusic = a.snd.NoMusic })
	a.snd.Music(a.snd.want)
}

func onOff(off bool) string {
	if off {
		return "off"
	}
	return "on "
}

// switches shows the sound and music settings, if the caller can hear them.
func (a *App) switches(c, r, c2, r2 int) {
	if a.snd.Any() {
		a.text(c, r, Gold, "S")
		a.text(c+1, r, Pale, " sound:"+onOff(a.snd.Mute))
		a.hot = append(a.hot, zone{c, r, 11, 1, 's'})
	}
	if a.t.PCM {
		a.text(c2, r2, Gold, "M")
		a.text(c2+1, r2, Pale, " music:"+onOff(a.snd.NoMusic))
		a.hot = append(a.hot, zone{c2, r2, 11, 1, 'm'})
	}
}

func (a *App) pick() {
	sel := 0
	for {
		a.screen("pick")
		a.snd.Music("title")
		lv, mb := a.st.Top()
		col := func(c int, k, name string, lines []string, top []Score, mine string) {
			for i, l := range lines {
				a.text(c+4, 11+i, Pale, l)
			}
			a.text(c+4, 16, Dim, "Top score")
			if len(top) > 0 {
				a.text(c+4, 17, Gold, pad(top[0].Name, 16)+fmt.Sprintf("%10s", comma(top[0].Points)))
			} else {
				a.text(c+4, 17, Grey, "Nobody yet - be the first")
			}
			a.text(c+4, 18, Soft, mine)
		}
		at := a.p.Unlocked
		col(4, "1", "LEVELS", []string{"Eight ways to play", "New icons every level", "Power pieces", "64 levels to clear"}, lv, fmt.Sprintf("You: level %d, %s", at, comma(a.p.Total())))
		col(42, "2", "MARBLE MODE", []string{"Match for points", "No move limit", "Every swap must match", "Ends when none are left"}, mb, "You: "+comma(a.p.Marble))
		a.hot = append(a.hot, zone{4, 5, 34, 15, '1'}, zone{42, 5, 34, 15, '2'})
		a.text(17, 22, Gold, "1-2")
		a.text(20, 22, Pale, " or arrows")
		a.button(35, 22, 13, "Enter", " start")
		a.button(51, 22, 27, "Esc", " back")
		show := func() {
			for i, n := range []string{"1  LEVELS", "2  MARBLE MODE"} {
				fg := Soft
				if i == sel {
					n, fg = "► "+n+" ◄", Gold
				}
				a.center(4+38*i, 34, 5, fg, n)
			}
		}
		show()
	menu:
		for {
			switch a.key() {
			case KLeft, KRight, KUp, KDown, 9:
				sel = 1 - sel
				show()
				a.snd.Play("move")
			case '1':
				a.play(at)
				break menu
			case '2':
				a.play(0)
				break menu
			case 13, ' ':
				if sel == 0 {
					a.play(at)
				} else {
					a.play(0)
				}
				break menu
			case 27, 'q':
				return
			}
		}
	}
}

func stars(n int) string { return strings.Repeat("♦", n) + strings.Repeat("·", 3-n) }

func (a *App) levels() {
	sel := a.p.Unlocked - 1
	for {
		a.screen("levels")
		a.snd.Music("title")
		a.button(9, 22, KLeft, "◄", " ")
		a.button(24, 22, KRight, "►", " ")
		a.text(32, 22, Gold, "Up/Down")
		a.text(39, 22, Pale, " choose")
		a.button(49, 22, 13, "Enter", " play")
		a.button(62, 22, 27, "Esc", " back")
		show := func() {
			rd := sel / PerRound
			a.center(11, 13, 22, Gold, fmt.Sprintf("Round %d of 8", rd+1))
			for i := 0; i < PerRound; i++ {
				n, r := rd*PerRound+i, 4+2*i
				m := modes[i]
				mark, fg := " ", Pale
				if n == sel {
					mark, fg = "►", Gold
				}
				a.text(3, r, Gold, mark)
				a.text(4, r, fg, fmt.Sprintf("%2d ", n+1)+pad(m.Level, 14))
				a.text(48, r, fg, pad(m.Mode, 16))
				a.text(48, r+1, Dim, pad(m.Short, 22))
				switch {
				case n+1 > a.p.Unlocked:
					a.text(71, r, Grey, "locked")
				case n < len(a.p.Stars) && a.p.Stars[n] > 0:
					a.text(71, r, Green, stars(a.p.Stars[n])+"   ")
				default:
					a.text(71, r, Gold, "open  ")
				}
			}
		}
		show()
		for i := 0; i < PerRound; i++ {
			a.hot = append(a.hot, zone{2, 4 + 2*i, 76, 2, 1000 + i})
		}
	menu:
		for {
			k := a.key()
			old := sel
			switch {
			case k == KUp && sel > 0:
				sel--
			case k == KDown && sel < MaxLevels-1:
				sel++
			case k == KLeft && sel >= PerRound:
				sel -= PerRound
			case k == KRight && sel < MaxLevels-PerRound:
				sel += PerRound
			case k >= '1' && k <= '8':
				sel = sel/PerRound*PerRound + k - '1'
			case k == 27 || k == 'q':
				return
			}
			go_ := k == 13 || k == ' '
			if k >= 1000 && k < 1008 { // click once to choose, again to play
				sel = sel/PerRound*PerRound + k - 1000
				go_ = sel == old
			}
			if go_ {
				if sel+1 <= a.p.Unlocked {
					a.play(sel + 1)
					break menu
				}
				a.snd.Play("bad")
			}
			if sel != old {
				a.snd.Play("move")
				show()
			}
		}
	}
}

// icons lets the caller pick one set for every level, or let each level
// use its own. levelSet is the set in use when called from a game.
func (a *App) icons(levelSet int) {
	sel := a.p.Icons
	a.screen("icons")
	a.text(12, 22, Gold, "0-8")
	a.text(15, 22, Pale, " or arrows")
	a.button(32, 22, 13, "Enter", " use this set")
	a.button(56, 22, 27, "Esc", " back")
	show := func() {
		for i := 0; i <= 8; i++ {
			r, name := 4, "Each level's own set"
			if i > 0 {
				r, name = 3+2*i, sets[i-1].Name
			}
			mark, fg, use := " ", Pale, "      "
			if i == sel {
				mark, fg = "►", Gold
			}
			if i == a.p.Icons {
				use = "in use"
			}
			a.text(3, r, Gold, mark)
			a.text(4, r, fg, fmt.Sprintf("%d  %s", i, name))
			if i > 0 {
				a.text(7, r+1, Dim, sets[i-1].Wild+", "+sets[i-1].Burst)
			}
			a.text(68, r, Green, use)
		}
	}
	show()
	a.hot = append(a.hot, zone{2, 4, 76, 1, 1000})
	for i := 1; i <= 8; i++ {
		a.hot = append(a.hot, zone{2, 3 + 2*i, 76, 2, 1000 + i})
	}
	for {
		k := a.key()
		old := sel
		switch {
		case k == KUp && sel > 0:
			sel--
		case k == KDown && sel < 8:
			sel++
		case k >= '0' && k <= '8':
			sel = k - '0'
		case k >= 1000 && k <= 1008:
			sel = k - 1000
			if sel == old {
				k = 13
			}
		case k == 27 || k == 'q':
			return
		}
		if k == 13 || k == ' ' {
			a.save(func(q *Player) { q.Icons = sel })
			a.snd.Play("power")
			return
		}
		if sel != old {
			a.snd.Play("move")
			show()
		}
	}
}

func (a *App) top10(c, r, w int, l []Score) {
	a.text(c+4, r, Dim, "Name")
	a.text(c+w-8, r, Dim, "Points")
	for i := 0; i < 10; i++ {
		a.text(c, r+1+i, Grey, fmt.Sprintf("%2d", i+1))
		if i >= len(l) {
			a.text(c+4, r+1+i, Slate, "-")
			continue
		}
		fg := Pale
		if key(l[i].Name) == key(a.p.Name) {
			fg = Green
		}
		n := w - 17
		a.text(c+4, r+1+i, fg, pad(l[i].Name, n)+fmt.Sprintf("%11s", comma(l[i].Points)))
	}
}

func (a *App) scores() {
	lv, mb := a.st.Top()
	a.screen("scores")
	a.center(3, 34, 5, Gold, "LEVELS")
	a.center(41, 36, 5, Gold, "MARBLE MODE")
	a.top10(4, 7, 33, lv)
	a.top10(43, 7, 33, mb)
	a.text(4, 19, Soft, "You: "+comma(a.p.Total()))
	a.text(43, 19, Soft, "You: "+comma(a.p.Marble))
	a.center(14, 52, 22, Pale, "Press any key or click to go back.")
	a.anyKey()
}

func (a *App) anyKey() {
	for {
		if e := a.next(0); e.Key != KMouse || e.Act == MDown {
			return
		}
	}
}

func (a *App) rules() {
	a.screen("rules")
	for i, l := range []string{
		"Swap two neighbouring pieces to line up three or more of a kind.",
		"New pieces drop in, and lucky drops chain together for more points.",
		"",
		"~POWER PIECES",
		"Match 4 in a line     Line piece: clears its whole row or column",
		"Match in an L or T    Burst piece: swap it to clear a 3x3 block",
		"Match 5 in a line     Wild piece: swap it to clear every one of a kind",
		"",
		"~KEYBOARD",
		"Arrows move. Space picks a piece, then an arrow swaps it that way.",
		"H hint, I icons, S sound effects on or off, M music on or off, Q quit.",
		"",
		"~MOUSE",
		"Click a piece, then click the one next to it, or drag it that way.",
		"Click any button or menu line. Right-click to cancel or go back.",
	} {
		fg := Pale
		if strings.HasPrefix(l, "~") {
			l, fg = l[1:], Gold
		}
		if l != "" {
			a.text(4, 5+i, fg, l)
		}
	}
	a.center(14, 52, 22, Pale, "Press any key or click to go back.")
	a.anyKey()
}
