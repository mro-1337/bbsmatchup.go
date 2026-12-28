package main

import (
	"errors"
	"io"
)

// Conn is the caller's connection: a socket, or standard input and output.
type Conn interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Close()
}

var errGone = errors.New("caller hung up")

// telnetFilter drops telnet negotiation from the input. BBSes that hand
// over the raw socket leave it to the door.
type telnetFilter struct {
	c     Conn
	state int
	cr    bool
}

func (t *telnetFilter) Close()                      { t.c.Close() }
func (t *telnetFilter) Write(p []byte) (int, error) { return t.c.Write(p) }
func (t *telnetFilter) Read(p []byte) (int, error) {
	for {
		n, err := t.c.Read(p)
		if err != nil {
			return 0, err
		}
		out := p[:0]
		for _, b := range p[:n] {
			switch t.state {
			case 0:
				if b == 255 {
					t.state = 1
				} else if t.cr && (b == 0 || b == 10) {
					t.cr = false
				} else {
					t.cr = b == 13
					out = append(out, b)
				}
			case 1:
				switch {
				case b == 250:
					t.state = 3
				case b >= 251 && b <= 254:
					t.state = 2
				case b == 255:
					out = append(out, b)
					t.state = 0
				default:
					t.state = 0
				}
			case 2:
				t.state = 0
			case 3:
				if b == 255 {
					t.state = 4
				}
			case 4:
				if b == 240 {
					t.state = 0
				} else {
					t.state = 3
				}
			}
		}
		if len(out) > 0 {
			return len(out), nil
		}
	}
}

type stdConn struct {
	in      io.Reader
	out     io.Writer
	restore func()
}

func (s *stdConn) Read(p []byte) (int, error)  { return s.in.Read(p) }
func (s *stdConn) Write(p []byte) (int, error) { return s.out.Write(p) }
func (s *stdConn) Close() {
	if s.restore != nil {
		s.restore()
	}
}
