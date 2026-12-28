// BBS Match Up: a match-three door game for bulletin board systems.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const version = "1.1.2"

// Drop holds what the game needs from DOOR32.SYS.
type Drop struct {
	Comm, Handle, Minutes, Node int
	BBS, Name                   string
}

func readDrop(path string) (*Drop, error) {
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		found := ""
		ents, _ := os.ReadDir(path)
		for _, e := range ents {
			if strings.EqualFold(e.Name(), "door32.sys") {
				found = filepath.Join(path, e.Name())
			}
		}
		if found == "" {
			return nil, fmt.Errorf("no DOOR32.SYS in %s", path)
		}
		path = found
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var l []string
	for s := bufio.NewScanner(f); s.Scan(); {
		l = append(l, strings.TrimSpace(s.Text()))
	}
	if len(l) < 11 {
		return nil, fmt.Errorf("%s has %d lines, expected 11: is it really a DOOR32.SYS?", path, len(l))
	}
	n := func(i int) int { v, _ := strconv.Atoi(l[i]); return v }
	d := &Drop{Comm: n(0), Handle: n(1), BBS: l[3], Minutes: n(8), Node: n(10), Name: clean(l[6])}
	if d.Name == "" {
		d.Name = clean(l[5])
	}
	return d, nil
}

// clean keeps printable ASCII, which is all the score list can show.
func clean(s string) string {
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s) && len(b) < 35; i++ {
		if s[i] >= 32 && s[i] < 127 {
			b = append(b, s[i])
		}
	}
	return strings.TrimSpace(string(b))
}

func fail(f string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, "bbsmatchup: "+f+"\r\n", a...)
	os.Exit(1)
}

func main() {
	exe, _ := os.Executable()
	home := filepath.Dir(exe)
	var (
		dropArg = flag.String("D", "", "path to DOOR32.SYS, or the folder it is in")
		local   = flag.Bool("local", false, "play in this window, without a BBS")
		stdio   = flag.Bool("stdio", false, "use standard input and output instead of the socket")
		utf8    = flag.Bool("utf8", false, "send UTF-8 text instead of CP437")
		force   = flag.String("gfx", "auto", "graphics: auto, jxl, sixel or ansi")
		name    = flag.String("name", "", "player name for -local")
		data    = flag.String("data", filepath.Join(home, "data"), "folder for saved games and scores")
		idle    = flag.Int("idle", 5, "minutes without a key before the caller is returned to the BBS")
		reset   = flag.Bool("reset", false, "erase all saved games and scores, then exit")
		scores  = flag.Bool("scores", false, "print the high scores, then exit")
		ver     = flag.Bool("version", false, "show the version, then exit")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "BBS Match Up %s\n\n  bbsmatchup <path to DOOR32.SYS or its folder> [options]\n  bbsmatchup -local\n\nOptions:\n", version)
		flag.PrintDefaults()
	}
	// allow the drop file before or after the options
	var pos []string
	args := os.Args[1:]
	for len(args) > 0 {
		flag.CommandLine.Parse(args)
		args = flag.Args()
		if len(args) > 0 {
			pos = append(pos, args[0])
			args = args[1:]
		}
	}
	if *dropArg == "" && len(pos) > 0 {
		*dropArg = pos[0]
	}
	st := &Store{*data}
	switch {
	case *ver:
		fmt.Println("BBS Match Up", version)
		return
	case *reset:
		err := st.with(func(m map[string]*Player) bool {
			for k := range m {
				delete(m, k)
			}
			st.bulletins(m)
			return true
		})
		if err != nil {
			fail("%v", err)
		}
		fmt.Println("All saved games and scores erased.")
		return
	case *scores:
		l, m := st.Top()
		for i, t := range [][]Score{l, m} {
			fmt.Println([]string{"LEVELS", "MARBLE MODE"}[i])
			for j, s := range t {
				fmt.Printf("%2d  %-30s %10s\n", j+1, s.Name, comma(s.Points))
			}
		}
		return
	}
	d := &Drop{Name: *name}
	if !*local {
		if *dropArg == "" {
			flag.Usage()
			os.Exit(2)
		}
		var err error
		if d, err = readDrop(*dropArg); err != nil {
			fail("%v", err)
		}
	}
	if d.Name == "" {
		if d.Name = clean(os.Getenv("USER") + os.Getenv("USERNAME")); d.Name == "" {
			d.Name = "Local player"
		}
	}
	var c Conn
	if !*local && !*stdio && d.Comm == 2 {
		s, err := openSocket(d.Handle)
		if err != nil && runtime.GOOS == "linux" {
			s = nil // some Linux setups connect the door through standard input instead
		} else if err != nil {
			fail("cannot use socket %d from the drop file (%v). Check that the BBS runs this as a DOOR32 socket door, or add -stdio.", d.Handle, err)
		}
		if s != nil {
			c = &telnetFilter{c: s}
		} else {
			c = openStdio()
		}
	} else if d.Comm == 1 {
		fail("serial connections are not supported; this door needs a socket or -stdio")
	} else {
		c = openStdio()
	}
	p, err := st.Load(d.Name)
	if err != nil {
		c.Write([]byte("\r\nBBS Match Up cannot open its score file. Please tell the sysop.\r\n"))
		c.Close()
		fail("%v", err)
	}
	t := NewTerm(c, *utf8 || *local)
	t.idle = time.Duration(*idle) * time.Minute
	if d.Minutes > 0 {
		t.deadline = time.Now().Add(time.Duration(d.Minutes) * time.Minute)
	}
	code := 0
	stop := func() {}
	func() {
		defer func() {
			stop()
			if r := recover(); r != nil {
				q, ok := r.(quit)
				t.Restore()
				if !ok {
					c.Close()
					panic(r)
				}
				switch q.why {
				case KIdle:
					t.W("\r\nNo keys pressed for a while, so back to the BBS you go.\r\n")
				case KTime:
					t.W("\r\nYour time is up. Your scores are saved.\r\n")
				}
				t.Flush()
				return
			}
			t.Restore()
			t.W("Thanks for playing BBS Match Up!\r\n")
			t.Flush()
		}()
		t.Detect()
		if t.gone {
			panic(quit{KGone})
		}
		if *force == "sixel" {
			t.Sixel = t.CW*t.Cols >= W // take the sysop's word for it
		}
		all := gfxModes(t)
		g := all[0]
		for i := len(all) - 1; i >= 0; i-- {
			n := strings.ToLower(all[i].Name())
			if *force == n || *force == "jxl" && strings.HasPrefix(n, "jpeg") {
				g = all[i]
			}
		}
		t.W("\x1b[?25l")
		t.MouseOn()
		snd := newSound(t, p)
		stop = snd.Stop
		a := &App{t: t, g: g, all: all, st: st, p: p, node: d.Node, snd: snd, seeds: rand.New(rand.NewSource(time.Now().UnixNano()))}
		a.Run()
	}()
	c.Close()
	os.Exit(code)
}
