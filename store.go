package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Player is one caller's saved game.
type Player struct {
	Name     string    `json:"name"`
	Unlocked int       `json:"unlocked"` // highest level open
	Best     []int     `json:"best"`     // best score for each level
	Stars    []int     `json:"stars"`
	Marble   int       `json:"marble"`
	Icons    int       `json:"icons"` // 0 = whatever the level uses, 1-8 = always that set
	Mute     bool      `json:"mute"`  // sound effects off
	NoMusic  bool      `json:"no_music"`
	LastOn   time.Time `json:"last_on"`
}

func (p *Player) Total() int {
	t := 0
	for _, v := range p.Best {
		t += v
	}
	return t
}

// Store keeps every player in one JSON file. Each change happens under a
// file lock, so any number of nodes can play at once.
type Store struct{ dir string }

func (s *Store) with(f func(m map[string]*Player) bool) error {
	if err := os.MkdirAll(s.dir, 0o775); err != nil {
		return err
	}
	lk, err := os.OpenFile(filepath.Join(s.dir, "players.lock"), os.O_CREATE|os.O_RDWR, 0o664)
	if err != nil {
		return err
	}
	defer lk.Close()
	if err := lockFile(lk); err != nil {
		return err
	}
	defer unlockFile(lk)
	path := filepath.Join(s.dir, "players.json")
	m := map[string]*Player{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("%s is damaged: %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if !f(m) {
		return nil
	}
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", b, 0o664); err != nil {
		return err
	}
	return replaceFile(path+".new", path)
}

func key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func (s *Store) Load(name string) (*Player, error) {
	p := &Player{Name: name, Unlocked: 1}
	err := s.with(func(m map[string]*Player) bool {
		if q := m[key(name)]; q != nil {
			p = q
		}
		if p.Unlocked < 1 {
			p.Unlocked = 1
		}
		return false
	})
	return p, err
}

// Update applies one change to a player and refreshes the score bulletins.
func (s *Store) Update(p *Player, change func(q *Player)) error {
	err := s.with(func(m map[string]*Player) bool {
		q := m[key(p.Name)]
		if q == nil {
			q = &Player{Name: p.Name, Unlocked: 1}
			m[key(p.Name)] = q
		}
		change(q)
		q.LastOn = time.Now().Truncate(time.Second)
		*p = *q
		s.bulletins(m)
		return true
	})
	return err
}

type Score struct {
	Name   string
	Points int
}

func top(m map[string]*Player, marble bool) []Score {
	var out []Score
	for _, p := range m {
		n := p.Total()
		if marble {
			n = p.Marble
		}
		if n > 0 {
			out = append(out, Score{p.Name, n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Points != out[j].Points {
			return out[i].Points > out[j].Points
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

func (s *Store) Top() (levels, marble []Score) {
	s.with(func(m map[string]*Player) bool {
		levels, marble = top(m, false), top(m, true)
		return false
	})
	return
}

func recordLevel(q *Player, level, score, stars int, won bool) {
	if !won {
		return
	}
	for len(q.Best) < level {
		q.Best = append(q.Best, 0)
	}
	for len(q.Stars) < level {
		q.Stars = append(q.Stars, 0)
	}
	if score > q.Best[level-1] {
		q.Best[level-1] = score
	}
	if stars > q.Stars[level-1] {
		q.Stars[level-1] = stars
	}
	if q.Unlocked <= level && level < MaxLevels {
		q.Unlocked = level + 1
	}
}

// bulletins writes scores.txt and scores.ans for the BBS to display.
func (s *Store) bulletins(m map[string]*Player) {
	a, b := top(m, false), top(m, true)
	row := func(l []Score, i int) (string, string) {
		if i < len(l) {
			return clip(l[i].Name, 20), comma(l[i].Points)
		}
		return "-", ""
	}
	var t, n strings.Builder
	t.WriteString("BBS MATCH UP - HIGH SCORES\r\n\r\n    LEVELS                             MARBLE MODE\r\n    Name                    Points     Name                    Points\r\n")
	n.WriteString("\x1b[0m\x1b[2J\x1b[H\x1b[1;33mBBS MATCH UP\x1b[0;37m - HIGH SCORES\r\n\r\n    \x1b[1;36mLEVELS                             MARBLE MODE\r\n    \x1b[0;36mName                    Points     Name                    Points\r\n")
	for i := 0; i < 10; i++ {
		x, p := row(a, i)
		y, q := row(b, i)
		fmt.Fprintf(&t, "%2d  %-20s%10s     %-20s%10s\r\n", i+1, x, p, y, q)
		fmt.Fprintf(&n, "\x1b[1;30m%2d  \x1b[1;37m%-20s\x1b[1;33m%10s     \x1b[1;37m%-20s\x1b[1;33m%10s\r\n", i+1, x, p, y, q)
	}
	n.WriteString("\x1b[0m")
	os.WriteFile(filepath.Join(s.dir, "scores.txt"), []byte(t.String()), 0o664)
	os.WriteFile(filepath.Join(s.dir, "scores.ans"), []byte(n.String()), 0o664)
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func comma(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
