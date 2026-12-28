package main

import (
	"fmt"
	"math"
)

// Music and effects are 16-bit PCM WAV files. SyncTERM keeps them in its
// cache next to the pictures, decodes them into numbered slots, and mixes
// them itself, so music and effects play together.

const (
	musicChan = 3 // looping music
	fxChan    = 4 // effects take turns on 4 to 7, so they can overlap
	fxChans   = 4
	playSlot  = 99  // playing a slot empties it, so copies are played
	fxSlot    = 100 // effects are kept from here
	musicSlot = 160 // and music from here
)

var fxNames = []string{"move", "bad", "tick", "power", "blast", "weed", "splash", "cpu", "win", "lose", "high",
	"match1", "match2", "match3", "match4", "match5", "match6", "tune0", "tune1", "tune2", "tune3", "tune4", "tune5"}

// one track for the menus, then one for each mode
var musicNames = []string{"title", "switchon", "bigorder", "longhaul", "countdown", "hightide", "garden", "tune", "sysop", "marble"}

// Simple note patterns, MIDI number and milliseconds, for copies of SyncTERM
// that have the audio mixer but cannot decode sound files.
type note struct{ n, ms int }

var beeps = map[string][]note{
	"move": {{76, 40}}, "bad": {{52, 70}, {47, 110}}, "tick": {{88, 30}}, "cpu": {{58, 60}, {65, 60}},
	"power": {{67, 45}, {74, 45}, {79, 45}, {86, 90}}, "blast": {{45, 50}, {57, 40}, {50, 40}, {38, 130}},
	"weed": {{64, 40}, {59, 40}, {69, 70}}, "splash": {{83, 35}, {78, 35}, {74, 35}, {71, 60}},
	"win":  {{67, 90}, {71, 90}, {69, 90}, {74, 90}, {78, 90}, {76, 90}, {81, 90}, {86, 320}},
	"lose": {{62, 150}, {58, 150}, {60, 150}, {53, 400}}, "high": {{74, 70}, {78, 70}, {81, 70}, {79, 70}, {83, 70}, {86, 300}},
}
var tune = [6]int{62, 66, 69, 71, 74, 78} // Follow the Tune: one pitch for each icon

type Sound struct {
	t       *Term
	Mute    bool // effects off
	NoMusic bool
	loaded  map[string]bool
	want    string // the track that belongs on this screen
	playing string
	ch      int
}

func newSound(t *Term, p *Player) *Sound {
	return &Sound{t: t, Mute: p.Mute, NoMusic: p.NoMusic, loaded: map[string]bool{}}
}

// Any reports whether the caller can hear anything at all.
func (s *Sound) Any() bool { return s.t.Audio }

func (s *Sound) load(slot int, file string) {
	if s.loaded[file] {
		return
	}
	s.loaded[file] = true
	n := s.t.need("snd/"+file, "Loading the music and sounds (first visit only)...")
	s.t.APC("A;Load;S=%d;%s", slot, n)
}

// Prepare sends the effects ahead of time so the first ones are not late.
func (s *Sound) Prepare() {
	if s.t.PCM && !s.Mute {
		for i, n := range fxNames {
			s.load(fxSlot+i, "fx_"+n+".wav")
		}
	}
}

func (s *Sound) Play(name string) {
	if s.Mute || !s.t.Audio {
		return
	}
	s.ch = (s.ch + 1) % fxChans
	c := fxChan + s.ch
	if s.t.PCM {
		for i, n := range fxNames {
			if n == name {
				s.load(fxSlot+i, "fx_"+n+".wav")
				s.t.APC("A;Copy;S=%d;D=%d", fxSlot+i, playSlot)
				s.t.APC("A;Flush;C=%d;O=10", c)
				s.t.APC("A;Queue;C=%d;S=%d;V=80", c, playSlot)
			}
		}
		return
	}
	s.t.APC("A;Flush;C=%d;O=10", c)
	for _, n := range beeps[name] {
		s.t.APC("A;Synth;S=%d;W=SINE_HARM;F=%.0f;T=%d", playSlot, 440*math.Pow(2, float64(n.n-69)/12), n.ms)
		s.t.APC("A;Queue;C=%d;S=%d;I=4;O=%d;V=50", c, playSlot, n.ms/2)
	}
}

func (s *Sound) Match(chain int) {
	n := min(chain, 6)
	k := fmt.Sprintf("match%d", n)
	beeps[k] = []note{{64 + 2*n, 45}, {69 + 2*n, 45}, {73 + 2*n, 70}}
	s.Play(k)
}

func (s *Sound) Tune(i int8) {
	k := fmt.Sprintf("tune%d", i)
	beeps[k] = []note{{tune[i], 150}, {tune[i] + 12, 220}}
	s.Play(k)
}

// Music fades to a track and loops it. An empty name fades to silence.
func (s *Sound) Music(name string) {
	s.want = name
	if s.NoMusic {
		name = ""
	}
	if !s.t.PCM || name == s.playing {
		return
	}
	s.playing = name
	if name == "" {
		s.t.APC("A;Flush;C=%d;O=400", musicChan)
		return
	}
	for i, n := range musicNames {
		if n == name {
			s.load(musicSlot+i, "mus_"+n+".wav")
			s.t.APC("A;Copy;S=%d;D=%d", musicSlot+i, playSlot)
			s.t.APC("A;Queue;C=%d;S=%d;L;X;I=500;V=38", musicChan, playSlot)
		}
	}
}

// Stop silences everything before the caller goes back to the BBS.
func (s *Sound) Stop() {
	if !s.t.Audio {
		return
	}
	s.t.APC("A;Flush;C=%d;O=300", musicChan)
	for i := 0; i < fxChans; i++ {
		s.t.APC("A;Flush;C=%d;O=100", fxChan+i)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
