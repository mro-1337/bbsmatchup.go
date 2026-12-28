package main

import (
	"testing"
	"time"
)

func check(t *testing.T, g *Game) {
	t.Helper()
	if n := len(g.runs()); n != 0 && !g.Over {
		t.Fatalf("mode %d: %d matches left standing", g.Mode, n)
	}
	w := 0
	g.each(func(p Pt, c Cell) {
		if c.K == Empty {
			t.Fatalf("mode %d: hole at %v", g.Mode, p)
		}
		if c.K == Weed {
			w++
		}
	})
	if g.Mode == Garden && w != g.Weeds {
		t.Fatalf("weed count %d, board has %d", g.Weeds, w)
	}
}

// play runs one game. skill 1 always takes the best move, 0 always a random one.
func play(t *testing.T, level int, seed int64, skill float64) *Game {
	g := NewGame(level, seed)
	check(t, g)
	for n := 0; !g.Over; n++ {
		if n > 3000 {
			break
		}
		if g.CPUTurn {
			m := g.CPUMove()
			g.Play(m.A, m.B)
			continue
		}
		ms := g.Board.Moves()
		if len(ms) == 0 {
			t.Fatalf("mode %d stuck", g.Mode)
		}
		m := ms[g.rng.Intn(len(ms))]
		if g.rng.Float64() < skill {
			m, _ = g.BestMove()
		}
		if !g.Play(m.A, m.B) {
			t.Fatal("valid move refused")
		}
		check(t, g)
		g.Tick(2800 * time.Millisecond) // about how long a person takes
	}
	return g
}

func TestBalance(t *testing.T) {
	const n = 150
	for _, round := range []int{0, 3, 7} {
		for m := 0; m < 8; m++ {
			var win [2]int
			score, stars := 0, 0
			for i := 0; i < n; i++ {
				for s, sk := range []float64{0.25, 0.9} {
					g := play(t, round*8+m+1, int64(i*2+s), sk)
					if g.Won {
						win[s]++
						if s == 1 {
							stars += g.Stars()
						}
					}
					if s == 1 {
						score += g.Score
					}
				}
			}
			t.Logf("round %d %-16s casual %3d%%  sharp %3d%%  avg score %6d  stars %.1f", round+1, modes[m].Mode, win[0]*100/n, win[1]*100/n, score/n, float64(stars)/float64(win[1]+1))
		}
	}
	var tot, mv, max int
	for i := 0; i < n; i++ {
		g := play(t, 0, int64(i), 0.5)
		tot += g.Score
		mv += g.Used
		if g.Used > max {
			max = g.Used
		}
	}
	t.Logf("marble mode avg score %d, avg moves %d, longest %d", tot/n, mv/n, max)
}
