package main

import (
	"bytes"
	"compress/zlib"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"unicode/utf8"
)

//go:embed assets
var assets embed.FS

func asset(n string) []byte {
	b, err := assets.ReadFile("assets/" + n)
	if err != nil {
		panic(err)
	}
	return b
}

// Interface colours: the first sixteen entries of every picture's palette.
const (
	Panel = iota
	White
	Pale
	Gold
	Dim
	Green
	Red
	Black
	Cyan
	Yellow
	Grey
	Navy
	Soft
	Slate
	Dark
	Orange
)

var rgb = [16][3]int{{13, 13, 38}, {255, 255, 255}, {235, 235, 250}, {255, 214, 110}, {153, 153, 204}, {153, 224, 82}, {255, 89, 89}, {0, 0, 0}, {89, 204, 255}, {255, 217, 77}, {112, 112, 153}, {51, 77, 158}, {191, 191, 224}, {51, 51, 89}, {20, 31, 64}, {255, 140, 38}}
var ansi = [16]int{0, 15, 15, 14, 3, 10, 12, 0, 11, 14, 8, 1, 7, 8, 0, 6}

const (
	TileS  = 48
	BoardX = 8
	BoardY = 32
	W      = 640
	H      = 384
)

// Tile codes: row*9+column in the icon sheet.
const (
	tEmpty  = 8
	tWeed   = 1*9 + 8
	tPop    = 2*9 + 8
	tPopLit = 4*9 + 8
	tLine   = 1*9 + 6 // line marker on its own, for the legend
)

// Gfx draws the game one way or another.
type Gfx interface {
	Name() string
	Screen(name string)      // a full picture; set names ("candy") are game boards
	Tile(code, x, y int)     // one 48x48 icon, position in pixels
	Frame(x, y, col int)     // outline around a tile
	Bar(x, y, w, h, col int) // solid strip inside a tile
	Text(col, row, fg int, s string)
	Fast() bool // quick enough to show every step of a fall
}

// ---- JPEG XL: pictures are cached by SyncTERM and pasted from memory ----

type jxlGfx struct {
	t     *Term
	set   string
	split bool           // send each icon as its own picture instead of pasting
	icons map[int][]byte // the current set, for split
}

func (g *jxlGfx) Name() string {
	if g.split {
		return "JPEG XL 2"
	}
	return "JPEG XL 1"
}
func (g *jxlGfx) Fast() bool { return !g.split }

func (g *jxlGfx) need(file string) string {
	return g.t.need(file, "Loading the artwork (first visit only)...")
}

func (g *jxlGfx) Screen(name string) {
	isSet := false
	for i := range sets {
		isSet = isSet || sets[i].File == name
	}
	file := "ui_" + name + ".jxl"
	if isSet {
		file = name + "_bg.jxl"
		if g.split {
			g.load(name)
		} else {
			ic := g.need(name + "_ic.jxl")
			if g.set != name {
				g.t.APC("C;LoadJXL;B=0;%s", ic)
			}
		}
		g.set = name
	}
	f := g.need(file)
	g.t.W("\x1b[0m\x1b[2J")
	g.t.APC("C;DrawJXL;DX=0;DY=0;%s", f)
}

func (g *jxlGfx) paste(sx, sy, w, h, x, y int) {
	g.t.APC("P;Paste;SX=%d;SY=%d;SW=%d;SH=%d;DX=%d;DY=%d;B=0", sx, sy, w, h, x, y)
}

// load unpacks a set's separate icon pictures.
func (g *jxlGfx) load(name string) {
	g.icons = map[int][]byte{}
	for b := asset(name + ".tiles"); len(b) > 4; {
		code, n := int(binary.LittleEndian.Uint16(b)), int(binary.LittleEndian.Uint16(b[2:]))
		g.icons[code] = b[4 : 4+n]
		b = b[4+n:]
	}
}

func (g *jxlGfx) Tile(code, x, y int) {
	if g.split {
		n := g.t.needData(fmt.Sprintf("%s_%02d.jxl", g.set, code), "Loading the artwork (first visit only)...", g.icons[code])
		g.t.APC("C;DrawJXL;DX=%d;DY=%d;%s", x, y, n)
		return
	}
	g.paste(code%9*TileS, code/9*TileS, TileS, TileS, x, y)
}
func (g *jxlGfx) Bar(x, y, w, h, col int) {
	if g.split { // a small plain picture, needing no decoder
		c := rgb[col]
		b := append([]byte(fmt.Sprintf("P6\n%d %d\n255\n", w, h)), bytes.Repeat([]byte{byte(c[0]), byte(c[1]), byte(c[2])}, w*h)...)
		g.t.APC("C;DrawPPMBlob;DX=%d;DY=%d;%s", x, y, base64.StdEncoding.EncodeToString(b))
		return
	}
	sx, sy := solid(col)
	g.paste(sx, sy, w, h, x, y)
}
func (g *jxlGfx) Frame(x, y, col int) { frame(g, x, y, col) }

// solid finds a plain 48x48 block of a colour in the icon sheet.
func solid(col int) (int, int) {
	switch col {
	case White:
		return 7 * TileS, 1 * TileS
	case Yellow:
		return 7 * TileS, 2 * TileS
	case Cyan:
		return 6 * TileS, 4 * TileS
	}
	return 7 * TileS, 4 * TileS // panel
}

func frame(g Gfx, x, y, col int) {
	g.Bar(x, y, TileS, 3, col)
	g.Bar(x, y+TileS-3, TileS, 3, col)
	g.Bar(x, y, 3, TileS, col)
	g.Bar(x+TileS-3, y, 3, TileS, col)
}

func (g *jxlGfx) Text(col, row, fg int, s string) {
	c, p := rgb[fg], rgb[Panel]
	g.t.F("\x1b[%d;%dH\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm", row+1, col+1, c[0], c[1], c[2], p[0], p[1], p[2])
	g.t.out.Write(to437(s))
}

// ---- Sixel: the picture is kept here and changed parts are sent ----

type pic struct {
	w, h int
	px   []byte
}
type pixFile struct {
	pal  []byte
	pics []pic
}

var uiNames = []string{"title", "pick", "levels", "icons", "scores", "win", "lose", "rules"}

func loadPix(name string) *pixFile {
	z, err := zlib.NewReader(bytes.NewReader(asset(name + ".pix")))
	if err != nil {
		panic(err)
	}
	b, err := io.ReadAll(z)
	if err != nil {
		panic(err)
	}
	f := &pixFile{pal: b[:720]}
	for b = b[720:]; len(b) > 4; {
		w, h := int(binary.LittleEndian.Uint16(b)), int(binary.LittleEndian.Uint16(b[2:]))
		f.pics = append(f.pics, pic{w, h, b[4 : 4+w*h]})
		b = b[4+w*h:]
	}
	return f
}

type sixGfx struct {
	t    *Term
	fb   []byte
	cur  *pixFile
	name string
	font []byte
}

func newSixel(t *Term) *sixGfx {
	return &sixGfx{t: t, fb: make([]byte, W*H), font: asset("font.bin")}
}
func (g *sixGfx) Name() string { return "sixel" }
func (g *sixGfx) Fast() bool   { return false }

func (g *sixGfx) Screen(name string) {
	file, idx := name, 0
	for i, u := range uiNames {
		if u == name {
			file, idx = "ui", i
		}
	}
	if g.name != file {
		g.cur, g.name = loadPix(file), file
	}
	copy(g.fb, g.cur.pics[idx].px)
	g.t.W("\x1b[0m\x1b[2J")
	g.send(0, 0, W, H)
}

func (g *sixGfx) Tile(code, x, y int) {
	s := g.cur.pics[1]
	for r := 0; r < TileS; r++ {
		copy(g.fb[(y+r)*W+x:(y+r)*W+x+TileS], s.px[(code/9*TileS+r)*s.w+code%9*TileS:])
	}
	g.send(x, y, TileS, TileS)
}
func (g *sixGfx) fill(x, y, w, h, col int) {
	for r := y; r < y+h; r++ {
		for c := x; c < x+w; c++ {
			g.fb[r*W+c] = byte(col)
		}
	}
}
func (g *sixGfx) Bar(x, y, w, h, col int) { g.fill(x, y, w, h, col); g.send(x, y, w, h) }
func (g *sixGfx) Frame(x, y, col int) {
	g.fill(x, y, TileS, 3, col)
	g.fill(x, y+TileS-3, TileS, 3, col)
	g.fill(x, y, 3, TileS, col)
	g.fill(x+TileS-3, y, 3, TileS, col)
	g.send(x, y, TileS, TileS)
}
func (g *sixGfx) Text(col, row, fg int, s string) {
	b := to437(s)
	for i, ch := range b {
		for r := 0; r < 16; r++ {
			bits := g.font[int(ch)*16+r]
			for q := 0; q < 8; q++ {
				v := byte(Panel)
				if bits&(128>>uint(q)) != 0 {
					v = byte(fg)
				}
				g.fb[(row*16+r)*W+(col+i)*8+q] = v
			}
		}
	}
	g.send(col*8, row*16, len(b)*8, 16)
}

// send draws part of the picture. The area grows to whole character cells,
// because that is where a terminal can start a sixel image.
func (g *sixGfx) send(x, y, w, h int) {
	cw, ch := g.t.CW, g.t.CH
	x1, y1 := x+w, y+h
	x, y = x/cw*cw, y/ch*ch
	if x1 = (x1 + cw - 1) / cw * cw; x1 > W {
		x1 = W
	}
	if y1 = (y1 + ch - 1) / ch * ch; y1 > H {
		y1 = H
	}
	full := y1 >= g.t.Rows*ch // touches the last row: must not scroll
	if full {
		if g.t.SyncTERM && x == 0 && y == 0 {
			g.t.W("\x1b[?80h")
		} else {
			y1 = y + (g.t.Rows*ch-y-1)/6*6
			full = false
		}
	}
	g.t.F("\x1b[%d;%dH", y/ch+1, x/cw+1)
	g.encode(x, y, x1, y1)
	if full {
		g.t.W("\x1b[?80l")
	}
}

func (g *sixGfx) encode(x0, y0, x1, y1 int) {
	o := &g.t.out
	w := x1 - x0
	fmt.Fprintf(o, "\x1bP0;1;0q\"1;1;%d;%d", w, y1-y0)
	var seen [256]bool
	for y := y0; y < y1; y++ {
		for _, v := range g.fb[y*W+x0 : y*W+x1] {
			seen[v] = true
		}
	}
	for i, s := range seen {
		if s {
			p := g.cur.pal[i*3:]
			fmt.Fprintf(o, "#%d;2;%d;%d;%d", i, p[0], p[1], p[2])
		}
	}
	line := make([]byte, w)
	for y := y0; y < y1; y += 6 {
		var here [256]bool
		n := 6
		if y+n > y1 {
			n = y1 - y
		}
		for r := 0; r < n; r++ {
			for _, v := range g.fb[(y+r)*W+x0 : (y+r)*W+x1] {
				here[v] = true
			}
		}
		firstCol := true
		for c := 0; c < 256; c++ {
			if !here[c] {
				continue
			}
			last := -1
			for i := range line {
				line[i] = 0
			}
			for r := 0; r < n; r++ {
				for i, v := range g.fb[(y+r)*W+x0 : (y+r)*W+x1] {
					if int(v) == c {
						line[i] |= 1 << uint(r)
						if i > last {
							last = i
						}
					}
				}
			}
			if !firstCol {
				o.WriteByte('$')
			}
			firstCol = false
			fmt.Fprintf(o, "#%d", c)
			for i := 0; i <= last; {
				j := i
				for j <= last && line[j] == line[i] {
					j++
				}
				b := line[i] + 63
				if j-i > 3 {
					fmt.Fprintf(o, "!%d%c", j-i, b)
				} else {
					for ; i < j; i++ {
						o.WriteByte(b)
					}
				}
				i = j
			}
		}
		if y+6 < y1 {
			o.WriteByte('-')
		}
	}
	o.WriteString("\x1b\\")
}

// ---- Plain ANSI ----

type ansiGfx struct {
	t   *Term
	set int
}

func (g *ansiGfx) Name() string { return "ANSI" }
func (g *ansiGfx) Fast() bool   { return true }

func (g *ansiGfx) put(col, row, fg, bg int, s string) {
	order := [8]int{0, 4, 2, 6, 1, 5, 3, 7}
	b := 0
	if fg > 7 {
		b = 1
	}
	g.t.F("\x1b[%d;%dH\x1b[0;%d;%d;%dm", row+1, col+1, b, 30+order[fg&7], 40+order[bg&7])
	if g.t.utf8 {
		g.t.W(s)
	} else {
		g.t.out.Write(to437(s))
	}
}

func (g *ansiGfx) box(c, r, w, h, fg int) {
	line := func(a, m, z string) string {
		s := a
		for i := 0; i < w; i++ {
			s += m
		}
		return s + z
	}
	g.put(c-1, r-1, fg, 0, line("╔", "═", "╗"))
	for y := r; y < r+h; y++ {
		g.put(c-1, y, fg, 0, "║")
		g.put(c+w, y, fg, 0, "║")
	}
	g.put(c-1, r+h, fg, 0, line("╚", "═", "╝"))
}

func (g *ansiGfx) Screen(name string) {
	g.t.W("\x1b[0m\x1b[2J")
	title := map[string]string{"pick": "PICK A GAME", "levels": "LEVEL LIST", "icons": "CHOOSE YOUR ICONS", "scores": "HIGH SCORES", "rules": "HOW TO PLAY"}[name]
	if title != "" {
		g.put(40-len(title)/2, 1, 14, 0, title)
	}
	switch name {
	case "title":
		for i, l := range []string{
			"█▀▀▄ █▀▀▄ █▀▀▀   █▄ ▄█ ▄▀▀▄ ▀▀█▀▀ ▄▀▀▀ █  █   █  █ █▀▀▄",
			"█▀▀▄ █▀▀▄ ▀▀▀█   █ ▀ █ █▀▀█   █   █    █▀▀█   █  █ █▀▀▀",
			"▀▀▀  ▀▀▀  ▀▀▀▀   ▀   ▀ ▀  ▀   ▀    ▀▀▀ ▀  ▀    ▀▀  ▀   "} {
			g.put(12, 2+i, []int{15, 11, 9}[i], 0, l)
		}
		g.box(19, 8, 42, 7, 9)
		for i := 0; i < 6; i++ {
			for r := 0; r < 3; r++ {
				g.put(13+i*9, 17+r, glyphColor[i], 0, sets[0].G[i][r])
			}
		}
	case "pick":
		g.box(4, 5, 34, 15, 9)
		g.box(42, 5, 34, 15, 9)
		for i := 0; i < 4; i++ {
			for r := 0; r < 3; r++ {
				g.put(9+i*6, 7+r, glyphColor[i], 0, sets[0].G[i][r])
				g.put(47+i*6, 7+r, glyphColor[i], 0, sets[2].G[i][r])
			}
		}
	case "levels", "icons", "rules":
		g.box(2, 4, 76, 17, 9)
	case "scores":
		g.box(3, 5, 34, 15, 9)
		g.box(41, 5, 36, 15, 9)
	case "win", "lose":
		s, c := "CONNECTED!", 10
		if name == "lose" {
			s, c = "NO CARRIER", 12
		}
		g.put(14, 3, c, 0, s)
		g.box(2, 6, 36, 16, 9)
		g.box(41, 2, 37, 20, 9)
	default:
		for i := range sets {
			if sets[i].File == name {
				g.set = i
			}
		}
		g.box(52, 2, 26, 21, 6)
	}
}

func (g *ansiGfx) Text(col, row, fg int, s string) { g.put(col, row, ansi[fg], 0, s) }

func (g *ansiGfx) Tile(code, x, y int) {
	c, r := x/8, y/16
	row, k := code/9, code%9
	bg := [3]int{0, 1, 3}[row/3]
	switch {
	case code == tWeed:
		for i, s := range []string{" \\|/| ", " \\||/ ", "≈≈||≈≈"} {
			g.put(c, r+i, 2, 0, s)
		}
		return
	case code == tPop || code == tPopLit:
		for i, s := range []string{" \\  / ", " -**- ", " /  \\ "} {
			g.put(c, r+i, 14, bg, s)
		}
		return
	case k == 8:
		for i := 0; i < 3; i++ {
			g.put(c, r+i, 7, bg, "      ")
		}
		return
	}
	line := row % 3
	if code == tLine {
		g.put(c, r+1, 15, 0, "◄    ►")
		return
	}
	for i := 0; i < 3; i++ {
		g.put(c, r+i, glyphColor[k], bg, sets[g.set].G[k][i])
	}
	if line == 1 {
		g.put(c, r+1, 15, bg, "◄")
		g.put(c+5, r+1, 15, bg, "►")
	} else if line == 2 {
		g.put(c+5, r, 15, bg, "▲")
		g.put(c+5, r+2, 15, bg, "▼")
	}
}

func (g *ansiGfx) Frame(x, y, col int) {
	c, r, f := x/8, y/16, ansi[col]
	g.put(c, r, f, 0, "┌")
	g.put(c+5, r, f, 0, "┐")
	g.put(c, r+2, f, 0, "└")
	g.put(c+5, r+2, f, 0, "┘")
}
func (g *ansiGfx) Bar(x, y, w, h, col int) {}

func runes(s string) int { return utf8.RuneCountInString(s) }

// modes lists every way this terminal can show the game, best first.
func gfxModes(t *Term) []Gfx {
	var l []Gfx
	if t.JXL {
		one, two := &jxlGfx{t: t}, &jxlGfx{t: t, split: true}
		if t.NoPaste {
			l = append(l, two)
		} else {
			l = append(l, one, two)
		}
	}
	if t.Sixel {
		l = append(l, newSixel(t))
	}
	return append(l, &ansiGfx{t: t})
}
