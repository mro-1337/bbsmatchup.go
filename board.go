package main

import "math/rand"

// The board: 8 columns by 7 rows.
const (
	Cols = 8
	Rows = 7

	Wild  = 6 // clears every piece of one kind
	Burst = 7 // clears a 3x3 block
	Empty = 8
	Weed  = 9 // Garden Gauntlet only; never falls

	NoLine = 0
	LineH  = 1
	LineV  = 2
)

type Cell struct{ K, P int8 }
type Pt struct{ X, Y int }

type Board struct {
	C      [Rows][Cols]Cell
	Powers bool
	rng    *rand.Rand
}

func in(p Pt) bool { return p.X >= 0 && p.X < Cols && p.Y >= 0 && p.Y < Rows }

func (b *Board) at(p Pt) *Cell { return &b.C[p.Y][p.X] }

func adjacent(a, b Pt) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy == 1
}

// Fill deals a board with no ready-made match and at least one move.
func (b *Board) Fill() {
	for {
		for y := 0; y < Rows; y++ {
			for x := 0; x < Cols; x++ {
				for {
					k := int8(b.rng.Intn(6))
					if x > 1 && b.C[y][x-1].K == k && b.C[y][x-2].K == k {
						continue
					}
					if y > 1 && b.C[y-1][x].K == k && b.C[y-2][x].K == k {
						continue
					}
					b.C[y][x] = Cell{K: k}
					break
				}
			}
		}
		if len(b.Moves()) > 2 {
			return
		}
	}
}

type run struct {
	pts   []Pt
	kind  int8
	horiz bool
}

func (b *Board) runs() []run {
	var out []run
	scan := func(n int, at func(int) Pt, horiz bool) {
		for i := 0; i < n; {
			k := b.at(at(i)).K
			j := i + 1
			for j < n && b.at(at(j)).K == k {
				j++
			}
			if k < 6 && j-i >= 3 {
				r := run{kind: k, horiz: horiz}
				for q := i; q < j; q++ {
					r.pts = append(r.pts, at(q))
				}
				out = append(out, r)
			}
			i = j
		}
	}
	for y := 0; y < Rows; y++ {
		y := y
		scan(Cols, func(i int) Pt { return Pt{i, y} }, true)
	}
	for x := 0; x < Cols; x++ {
		x := x
		scan(Rows, func(i int) Pt { return Pt{x, i} }, false)
	}
	return out
}

func (b *Board) swap(p, q Pt) { *b.at(p), *b.at(q) = *b.at(q), *b.at(p) }

// Valid reports whether swapping p and q does anything.
func (b *Board) Valid(p, q Pt) bool {
	if !in(p) || !in(q) || !adjacent(p, q) {
		return false
	}
	a, c := b.at(p).K, b.at(q).K
	if a >= Empty || c >= Empty {
		return false
	}
	if a >= Wild || c >= Wild {
		return true
	}
	if a == c {
		return false
	}
	b.swap(p, q)
	ok := b.lineAt(p) || b.lineAt(q)
	b.swap(p, q)
	return ok
}

func (b *Board) lineAt(p Pt) bool {
	k := b.at(p).K
	if k >= 6 {
		return false
	}
	n := func(dx, dy int) int {
		c := 0
		for q := (Pt{p.X + dx, p.Y + dy}); in(q) && b.at(q).K == k; q.X, q.Y = q.X+dx, q.Y+dy {
			c++
		}
		return c
	}
	return n(1, 0)+n(-1, 0) >= 2 || n(0, 1)+n(0, -1) >= 2
}

type Move struct{ A, B Pt }

func (b *Board) Moves() []Move {
	var out []Move
	for y := 0; y < Rows; y++ {
		for x := 0; x < Cols; x++ {
			p := Pt{x, y}
			for _, q := range []Pt{{x + 1, y}, {x, y + 1}} {
				if b.Valid(p, q) {
					out = append(out, Move{p, q})
				}
			}
		}
	}
	return out
}

// Step describes one round of clearing.
type Step struct {
	Cleared []Pt
	Before  map[Pt]Cell
	Counts  [6]int
	Kinds   []int8 // kinds matched in a line this step
	Longest int
	Weeds   int
	Blasts  int
	Made    int
}

type set map[Pt]bool

// clear removes the marked cells, setting off any power pieces among them.
func (b *Board) clear(mark set, matched set, made map[Pt]Cell) *Step {
	st := &Step{Before: map[Pt]Cell{}}
	queue := make([]Pt, 0, len(mark))
	for y := 0; y < Rows; y++ { // fixed order keeps results repeatable
		for x := 0; x < Cols; x++ {
			if mark[Pt{x, y}] {
				queue = append(queue, Pt{x, y})
			}
		}
	}
	fired := set{}
	add := func(p Pt) {
		if in(p) && b.at(p).K != Empty && !mark[p] {
			mark[p] = true
			queue = append(queue, p)
		}
	}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		c := *b.at(p)
		if fired[p] {
			continue
		}
		fired[p] = true
		switch {
		case c.K == Burst:
			st.Blasts++
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					add(Pt{p.X + dx, p.Y + dy})
				}
			}
		case c.K == Wild && !matched[p]:
			st.Blasts++
			k := int8(b.rng.Intn(6))
			b.each(func(q Pt, d Cell) {
				if d.K == k {
					add(q)
				}
			})
		case c.K < 6 && c.P == LineH:
			st.Blasts++
			for x := 0; x < Cols; x++ {
				add(Pt{x, p.Y})
			}
		case c.K < 6 && c.P == LineV:
			st.Blasts++
			for y := 0; y < Rows; y++ {
				add(Pt{p.X, y})
			}
		}
	}
	// a match next to a weed pulls it
	for p := range matched {
		for _, q := range []Pt{{p.X + 1, p.Y}, {p.X - 1, p.Y}, {p.X, p.Y + 1}, {p.X, p.Y - 1}} {
			if in(q) && b.at(q).K == Weed {
				mark[q] = true
			}
		}
	}
	for y := 0; y < Rows; y++ {
		for x := 0; x < Cols; x++ {
			p := Pt{x, y}
			if !mark[p] {
				continue
			}
			c := *b.at(p)
			st.Before[p] = c
			st.Cleared = append(st.Cleared, p)
			if c.K < 6 {
				st.Counts[c.K]++
			} else if c.K == Weed {
				st.Weeds++
			}
			b.C[y][x] = Cell{K: Empty}
		}
	}
	for p, c := range made {
		*b.at(p) = c
		st.Made++
	}
	return st
}

func (b *Board) each(f func(Pt, Cell)) {
	for y := 0; y < Rows; y++ {
		for x := 0; x < Cols; x++ {
			f(Pt{x, y}, b.C[y][x])
		}
	}
}

// Match clears every line of three or more. swapped says where the player
// moved, which is where a new power piece should appear.
func (b *Board) Match(swapped []Pt) *Step {
	rs := b.runs()
	if len(rs) == 0 {
		return nil
	}
	mark, matched, made := set{}, set{}, map[Pt]Cell{}
	owner := map[Pt]int{}
	used := make([]bool, len(rs))
	longest := 0
	var kinds []int8
	for i, r := range rs {
		kinds = append(kinds, r.kind)
		if len(r.pts) > longest {
			longest = len(r.pts)
		}
		for _, p := range r.pts {
			mark[p], matched[p] = true, true
			if j, ok := owner[p]; ok && b.Powers && len(r.pts) < 5 && len(rs[j].pts) < 5 {
				made[p] = Cell{K: Burst}
				used[i], used[j] = true, true
			}
			owner[p] = i
		}
	}
	if b.Powers {
		for i, r := range rs {
			if used[i] || len(r.pts) < 4 {
				continue
			}
			spot := r.pts[len(r.pts)/2]
			for _, p := range r.pts {
				for _, s := range swapped {
					if p == s {
						spot = p
					}
				}
			}
			if len(r.pts) >= 5 {
				made[spot] = Cell{K: Wild}
			} else if _, dup := made[spot]; !dup {
				c := Cell{K: r.kind, P: LineV}
				if r.horiz {
					c.P = LineH
				}
				made[spot] = c
			}
		}
	}
	st := b.clear(mark, matched, made)
	st.Kinds, st.Longest = kinds, longest
	return st
}

// Special handles a swap that involves a Wild or a Burst. The swap has
// already been made; p and q are its two squares.
func (b *Board) Special(p, q Pt) *Step {
	a, c := *b.at(p), *b.at(q)
	if a.K < Wild && c.K < Wild {
		return nil
	}
	mark, quiet := set{}, set{}
	kind := func(k int8) {
		b.each(func(r Pt, d Cell) {
			if d.K == k {
				mark[r] = true
			}
		})
	}
	switch {
	case a.K == Wild && c.K == Wild:
		b.each(func(r Pt, d Cell) {
			if d.K != Empty {
				mark[r] = true
			}
		})
		quiet[p], quiet[q] = true, true
	case a.K == Wild || c.K == Wild:
		w, o := p, c
		if c.K == Wild {
			w, o = q, a
		}
		mark[w], quiet[w] = true, true
		if o.K < 6 {
			kind(o.K)
		} else {
			kind(int8(b.rng.Intn(6)))
			mark[p], mark[q] = true, true
		}
	case a.K == Burst && c.K == Burst:
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if r := (Pt{q.X + dx, q.Y + dy}); in(r) && b.at(r).K != Empty {
					mark[r] = true
				}
			}
		}
		mark[p] = true
	default:
		if a.K == Burst {
			mark[p] = true
		} else {
			mark[q] = true
		}
	}
	st := b.clear(mark, quiet, nil)
	st.Longest = 4
	for k := 0; k < 6; k++ {
		if st.Counts[k] >= 3 {
			st.Kinds = append(st.Kinds, int8(k))
		}
	}
	return st
}

// Fall moves everything down one square and deals new pieces along the top.
// It returns false when nothing was left to move. Weeds stay put and pieces
// slide past them.
func (b *Board) Fall() bool {
	moved := false
	for x := 0; x < Cols; x++ {
		var slots []int // rows in this column, bottom first, without weeds
		for y := Rows - 1; y >= 0; y-- {
			if b.C[y][x].K != Weed {
				slots = append(slots, y)
			}
		}
		gap := -1
		for i, y := range slots {
			if b.C[y][x].K == Empty {
				gap = i
				break
			}
		}
		if gap < 0 {
			continue
		}
		moved = true
		for i := gap; i < len(slots)-1; i++ {
			b.C[slots[i]][x] = b.C[slots[i+1]][x]
		}
		b.C[slots[len(slots)-1]][x] = Cell{K: int8(b.rng.Intn(6))}
	}
	return moved
}

// Shuffle rearranges the pieces until there is a move and no ready match.
func (b *Board) Shuffle() {
	var pts []Pt
	b.each(func(p Pt, c Cell) {
		if c.K != Weed {
			pts = append(pts, p)
		}
	})
	for try := 0; ; try++ {
		b.rng.Shuffle(len(pts), func(i, j int) { b.swap(pts[i], pts[j]) })
		if try > 200 {
			for _, p := range pts {
				*b.at(p) = Cell{K: int8(b.rng.Intn(6))}
			}
		}
		if len(b.runs()) == 0 && len(b.Moves()) > 0 {
			return
		}
		if try > 5000 {
			return
		}
	}
}
