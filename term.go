package main

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"sync"
	"time"
)

const (
	KUp = 0x110000 + iota
	KDown
	KLeft
	KRight
	KMouse
	KGone // caller hung up
	KIdle // nothing pressed for too long
	KTime // out of time
	KTick // waited as long as asked
)

const (
	MDown = iota
	MUp
	MMove
)

type Event struct {
	Key  int
	X, Y int // mouse position in 80x24 cells, fractions kept as pixels
	Btn  int
	Act  int
}

type Term struct {
	c        Conn
	in       chan []byte
	pend     []byte
	mu       sync.Mutex
	out      bytes.Buffer
	utf8     bool
	SyncTERM bool
	Audio    bool              // SyncTERM's audio commands
	PCM      bool              // and it can decode sound files
	have     map[string]string // files already in SyncTERM's cache
	told     bool
	JXL      bool
	NoPaste  bool // draws JPEG XL files, but cannot copy pieces out of a loaded one
	Sixel    bool
	Cols     int
	Rows     int
	CW, CH   int // size of a character cell in pixels
	deadline time.Time
	idle     time.Duration
	gone     bool
	mouse    bool
}

func NewTerm(c Conn, utf8 bool) *Term {
	t := &Term{c: c, in: make(chan []byte, 64), utf8: utf8, Cols: 80, Rows: 24, CW: 8, CH: 16, idle: 5 * time.Minute}
	go func() {
		for {
			b := make([]byte, 512)
			n, err := c.Read(b)
			if err != nil {
				close(t.in)
				return
			}
			t.in <- b[:n]
		}
	}()
	return t
}

func (t *Term) W(s string)                   { t.out.WriteString(s) }
func (t *Term) F(f string, a ...interface{}) { fmt.Fprintf(&t.out, f, a...) }
func (t *Term) APC(f string, a ...interface{}) {
	t.out.WriteString("\x1b_SyncTERM:")
	fmt.Fprintf(&t.out, f, a...)
	t.out.WriteString("\x1b\\")
}

func (t *Term) Flush() {
	if t.out.Len() == 0 || t.gone {
		t.out.Reset()
		return
	}
	if _, err := t.c.Write(t.out.Bytes()); err != nil {
		t.gone = true
	}
	t.out.Reset()
}

// ask sends a query followed by a cursor report and collects replies until
// the cursor report arrives, which every ANSI terminal answers.
func (t *Term) ask(q string, wait time.Duration) []byte {
	t.W(q + "\x1b[6n")
	t.Flush()
	var got []byte
	end := time.After(wait)
	for {
		select {
		case b, ok := <-t.in:
			if !ok {
				t.gone = true
				return got
			}
			got = append(got, b...)
			if reCPR.Match(got) {
				return got
			}
		case <-end:
			return got
		}
	}
}

var (
	reCPR   = regexp.MustCompile(`\x1b\[(\d+);(\d+)R`)
	reCterm = regexp.MustCompile(`\x1b\[=67;84;101;114;109;(\d+);(\d+)`)
	reJXL   = regexp.MustCompile(`\x1b\[=1;1-?n`)
	reAudio = regexp.MustCompile(`\x1b\[=7;100;(\d)`)
	rePix   = regexp.MustCompile(`\x1b\[\?2;0;(\d+);(\d+)S`)
	reCell  = regexp.MustCompile(`\x1b\[6;(\d+);(\d+)t`)
	reDA    = regexp.MustCompile(`\x1b\[\?([\d;]+)c`)
	reCTDA  = regexp.MustCompile(`\x1b\[<0;([\d;]+)c`)
	reFiles = regexp.MustCompile(`([\w.]+)\t([0-9a-f]{32})`)
)

func num(b []byte) int { n, _ := strconv.Atoi(string(b)); return n }

// Detect works out what the caller's terminal can do.
func (t *Term) Detect() {
	t.W("\x1b[0m\x1b[2J\x1b[H\r\n  Checking your terminal...")
	r := t.ask("\x1b[c\x1b[s\x1b[999;999H", 4*time.Second)
	if m := reCPR.FindSubmatch(r); m != nil {
		t.Rows, t.Cols = num(m[1]), num(m[2])
	} else {
		return // no replies at all: plain ANSI
	}
	t.SyncTERM = reCterm.Match(r)
	px, py := 0, 0
	if t.SyncTERM {
		r = t.ask("\x1b[<c\x1b[?2;1S\x1b_SyncTERM:Q;JXL\x1b\\\x1b_SyncTERM:Q;libsndfile\x1b\\\x1b_SyncTERM:VER\x1b\\", 4*time.Second)
		t.NoPaste = bytes.Contains(r, []byte("GoTerm"))
		t.JXL = reJXL.Match(r)
		if m := reAudio.FindSubmatch(r); m != nil {
			t.Audio, t.PCM = true, m[1][0] == '1'
		}
		if m := reCTDA.FindSubmatch(r); m != nil {
			t.Sixel = bytes.Contains([]byte(";"+string(m[1])+";"), []byte(";4;"))
		}
		if m := rePix.FindSubmatch(r); m != nil {
			px, py = num(m[1]), num(m[2])
		}
		if px > 0 {
			t.CW = px / t.Cols
			t.CH = py / t.Rows
			if t.Rows == 24 && py%24 != 0 { // status line on: 25 rows of pixels
				t.CH = py / 25
			}
		} else {
			t.JXL, t.Sixel = false, false
		}
		// SyncTERM's text must match the pictures exactly for JPEG XL mode
		if t.CW != 8 || t.CH != 16 {
			t.JXL = false
		}
	} else {
		if m := reDA.FindSubmatch(r); m != nil {
			t.Sixel = bytes.Contains([]byte(";"+string(m[1])+";"), []byte(";4;"))
		}
		if t.Sixel {
			r = t.ask("\x1b[16t", 3*time.Second)
			if m := reCell.FindSubmatch(r); m != nil {
				t.CH, t.CW = num(m[1]), num(m[2])
			} else {
				t.CW, t.CH = 10, 20 // what most sixel terminals assume
			}
		}
	}
	if t.CW < 4 || t.CH < 6 || t.CW*t.Cols < 640 || t.CH*t.Rows < 384 {
		t.JXL, t.Sixel = false, false
	}
}

// need makes sure a file is in SyncTERM's cache and returns its name there.
func (t *Term) need(file, why string) string { return t.needData(file, why, asset(file)) }

func (t *Term) needData(file, why string, b []byte) string {
	if t.have == nil {
		t.have = map[string]string{}
		r := t.ask("\x1b_SyncTERM:C;L;bmu_*\x1b\\", 6*time.Second)
		for _, m := range reFiles.FindAllSubmatch(r, -1) {
			t.have[string(m[1])] = string(m[2])
		}
	}
	n := "bmu_" + path.Base(file)
	sum := md5.Sum(b)
	h := hex.EncodeToString(sum[:])
	if t.have[n] != h {
		if !t.told {
			t.told = true
			t.F("\x1b[0m\x1b[2J\x1b[12;%dH\x1b[1;36m%s\x1b[0m", 40-len(why)/2, why)
		}
		t.APC("C;S;%s;%s", n, base64.StdEncoding.EncodeToString(b))
		t.have[n] = h
	}
	return n
}

func (t *Term) MouseOn() {
	t.W("\x1b[?1000h\x1b[?1002h\x1b[?1006h")
	t.mouse = true
}

func (t *Term) Restore() {
	if t.mouse {
		t.W("\x1b[?1006l\x1b[?1002l\x1b[?1000l")
	}
	t.W("\x1b[?80l\x1b[0m\x1b[2J\x1b[H\x1b[?25h")
	t.Flush()
}

// Next returns the next key press or mouse action. With wait > 0 it gives up
// after that long and returns KTick.
func (t *Term) Next(wait time.Duration) Event {
	t.Flush()
	start := time.Now()
	for {
		if t.gone {
			return Event{Key: KGone}
		}
		if e, n := parse(t.pend, false); n > 0 {
			t.pend = t.pend[n:]
			if e.Key != 0 {
				return t.scale(e)
			}
			continue
		}
		d := t.idle - time.Since(start)
		what := KIdle
		if !t.deadline.IsZero() {
			if left := time.Until(t.deadline); left < d {
				d, what = left, KTime
			}
		}
		if wait > 0 && wait-time.Since(start) < d {
			d, what = wait-time.Since(start), KTick
		}
		half := len(t.pend) > 0 && d > 150*time.Millisecond
		if half {
			d = 150 * time.Millisecond
		}
		if d < 0 {
			d = 0
		}
		tm := time.NewTimer(d)
		select {
		case b, ok := <-t.in:
			tm.Stop()
			if !ok {
				t.gone = true
				return Event{Key: KGone}
			}
			t.pend = append(t.pend, b...)
		case <-tm.C:
			if half { // a lone Esc, or a sequence that never finished
				e, n := parse(t.pend, true)
				if n == 0 {
					n = len(t.pend)
				}
				t.pend = t.pend[n:]
				if e.Key != 0 {
					return t.scale(e)
				}
				continue
			}
			return Event{Key: what}
		}
	}
}

// scale converts a mouse cell to a pixel position on the 640x384 picture.
func (t *Term) scale(e Event) Event {
	if e.Key == KMouse {
		e.X = e.X*t.CW + t.CW/2
		e.Y = e.Y*t.CH + t.CH/2
	}
	return e
}

// parse takes one event from the front of b. n is 0 when more is needed.
func parse(b []byte, final bool) (Event, int) {
	if len(b) == 0 {
		return Event{}, 0
	}
	if b[0] != 27 {
		k := int(b[0])
		if k == 10 {
			k = 13
		}
		return Event{Key: k}, 1
	}
	if len(b) == 1 {
		if final {
			return Event{Key: 27}, 1
		}
		return Event{}, 0
	}
	if b[1] != '[' && b[1] != 'O' {
		if b[1] == '_' || b[1] == 'P' || b[1] == ']' { // stray reply: skip to its end
			if i := bytes.Index(b, []byte("\x1b\\")); i >= 0 {
				return Event{}, i + 2
			}
			return Event{}, 0
		}
		return Event{Key: 27}, 1
	}
	if b[1] == '[' && len(b) > 2 && b[2] == 'M' { // older mouse format
		if len(b) < 6 {
			return Event{}, 0
		}
		c := int(b[3]) - 32
		e := Event{Key: KMouse, X: int(b[4]) - 33, Y: int(b[5]) - 33, Btn: c & 3}
		if c&32 != 0 {
			e.Act = MMove
		} else if c&3 == 3 {
			e.Act, e.Btn = MUp, 0
		}
		if c&64 != 0 {
			return Event{}, 6
		}
		return e, 6
	}
	for i := 2; i < len(b); i++ {
		c := b[i]
		if c < 0x40 || c > 0x7e {
			continue
		}
		switch c {
		case 'A':
			return Event{Key: KUp}, i + 1
		case 'B':
			return Event{Key: KDown}, i + 1
		case 'C':
			return Event{Key: KRight}, i + 1
		case 'D':
			return Event{Key: KLeft}, i + 1
		case 'M', 'm':
			if b[2] == '<' {
				p := bytes.Split(b[3:i], []byte(";"))
				if len(p) == 3 {
					k := num(p[0])
					e := Event{Key: KMouse, X: num(p[1]) - 1, Y: num(p[2]) - 1, Btn: k & 3}
					if c == 'm' {
						e.Act = MUp
					} else if k&32 != 0 {
						e.Act = MMove
					}
					if k&64 != 0 { // wheel
						if k&1 == 0 {
							return Event{Key: KUp}, i + 1
						}
						return Event{Key: KDown}, i + 1
					}
					return e, i + 1
				}
			}
		}
		return Event{}, i + 1
	}
	return Event{}, 0
}
