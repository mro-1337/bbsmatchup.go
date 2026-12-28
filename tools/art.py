import cairocffi as C, math, random, numpy as np
pi=math.pi
def surf(w,h):
    s=C.ImageSurface(C.FORMAT_ARGB32,w,h); return s,C.Context(s)
def rad(cx,cy,r,stops,fx=None,fy=None):
    g=C.RadialGradient(fx if fx is not None else cx,fy if fy is not None else cy,0,cx,cy,r)
    for o,c in stops: g.add_color_stop_rgba(o,*c,*(() if len(c)==4 else (1,)))
    return g
def lin(x0,y0,x1,y1,stops):
    g=C.LinearGradient(x0,y0,x1,y1)
    for o,c in stops: g.add_color_stop_rgba(o,*c,*(() if len(c)==4 else (1,)))
    return g
def ell(c,x,y,rx,ry,a=0):
    c.save();c.translate(x,y);c.rotate(a);c.scale(rx,ry);c.new_sub_path();c.arc(0,0,1,0,2*pi);c.restore()
def paint(c,src,edge=None,w=1.6):
    c.set_source(src) if not isinstance(src,tuple) else c.set_source_rgba(*src)
    if edge:
        c.fill_preserve(); c.set_source_rgba(*edge); c.set_line_width(w); c.stroke()
    else: c.fill()
def shade(c):
    ell(c,24,42,14,3); paint(c,(0,0,0,.35))
# --- pieces, 48x48 ---

def rr(c,x,y,w,h,r):
    c.new_sub_path();c.arc(x+w-r,y+r,r,-pi/2,0);c.arc(x+w-r,y+h-r,r,0,pi/2);c.arc(x+r,y+h-r,r,pi/2,pi);c.arc(x+r,y+r,r,pi,1.5*pi);c.close_path()
def floppy(c):
    shade(c);c.move_to(7,6);c.line_to(36,6);c.line_to(42,12);c.line_to(42,42);c.line_to(7,42);c.close_path()
    paint(c,lin(7,6,42,42,[(0,(.42,.78,1)),(.5,(.13,.47,.98)),(1,(.05,.20,.70))]),(.03,.06,.30,1))
    rr(c,14,7,20,12,1);paint(c,lin(0,7,0,19,[(0,(.96,.98,1)),(1,(.62,.70,.80))]),(.10,.16,.35,1),1);c.rectangle(26,9,5,8);paint(c,(.08,.20,.55,1))
    rr(c,12,24,25,17,1);paint(c,(1,1,.96,1),(.10,.16,.35,1),1)
    for y in(29,33,37):c.move_to(15,y);c.line_to(34,y)
    c.set_source_rgb(.95,.45,.40);c.set_line_width(1.2);c.stroke()
def phone(c):
    shade(c);c.save();c.translate(24,24);c.rotate(-pi/4)
    c.move_to(-21,-2);c.curve_to(-21,-16,21,-16,21,-2);c.line_to(21,8);c.curve_to(21,12,8,12,8,8);c.line_to(8,2);c.curve_to(6,-2,-6,-2,-8,2);c.line_to(-8,8);c.curve_to(-8,12,-21,12,-21,8);c.close_path()
    paint(c,lin(0,-14,0,12,[(0,(1,.60,.50)),(.35,(.96,.18,.20)),(1,(.55,.02,.12))]),(.32,.01,.08,1))
    c.move_to(-15,-7);c.curve_to(-8,-12,8,-12,15,-7);c.set_source_rgba(1,.88,.82,.85);c.set_line_width(2);c.stroke()
    for s in(-14.5,14.5):
        for q in(-3,0,3):ell(c,s+q,8,1,1);paint(c,(.30,0,.06,1))
    c.restore()
def chip(c):
    shade(c)
    for y in(13,20,27,34):
        for x in(3,37):c.rectangle(x,y,8,3.6);paint(c,(.90,.93,.86,1),(.25,.30,.22,1),.8)
    rr(c,9,7,30,34,3);paint(c,lin(9,7,39,41,[(0,(.60,1,.45)),(.5,(.18,.76,.28)),(1,(.03,.40,.18))]),(.01,.20,.08,1))
    c.arc(24,8,4,0,pi);paint(c,(.02,.30,.12,1));rr(c,15,18,18,16,2);paint(c,(.03,.30,.13,1))
    c.set_source_rgb(.75,1,.55);c.set_line_width(1.5);c.move_to(19,22);c.line_to(29,22);c.move_to(19,26);c.line_to(29,26);c.move_to(19,30);c.line_to(25,30);c.stroke()
def bolt(c):
    shade(c);c.move_to(29,3);c.line_to(9,27);c.line_to(21,27);c.line_to(16,45);c.line_to(39,19);c.line_to(26,19);c.close_path();c.set_line_join(C.LINE_JOIN_ROUND)
    paint(c,lin(10,4,34,44,[(0,(1,1,.75)),(.45,(1,.88,.15)),(1,(.95,.55,.02))]),(.45,.22,.01,1),2)
def joy(c):
    ell(c,24,42,17,4);paint(c,(0,0,0,.35))
    c.move_to(9,30);c.line_to(39,30);c.line_to(44,42);c.line_to(4,42);c.close_path()
    paint(c,lin(0,30,0,42,[(0,(.86,.55,1)),(1,(.45,.12,.72))]),(.22,.03,.36,1))
    c.move_to(24,32);c.line_to(24,16);c.set_source_rgb(.22,.03,.36);c.set_line_width(7);c.stroke_preserve();c.set_source_rgb(.86,.82,.95);c.set_line_width(4);c.stroke()
    ell(c,24,13,10,10);paint(c,rad(24,13,12,[(0,(1,.85,1)),(.4,(.82,.36,1)),(1,(.42,.06,.66))],20,9),(.22,.03,.36,1))
    ell(c,36,34.5,3,1.8);paint(c,(1,.86,.95,1))
def mug(c):
    shade(c)
    c.new_sub_path();c.arc(35,28,7.5,-pi/2,pi/2);c.set_source_rgb(.35,.12,.01);c.set_line_width(7);c.stroke_preserve();c.set_source_rgb(1,.60,.18);c.set_line_width(4);c.stroke()
    c.move_to(8,18);c.line_to(10,38);c.curve_to(12,45,32,45,34,38);c.line_to(36,18);c.close_path()
    paint(c,lin(8,0,36,0,[(0,(1,.80,.42)),(.4,(1,.55,.12)),(1,(.72,.28,.03))]),(.35,.12,.01,1))
    ell(c,22,18,14,4.5);paint(c,(.30,.13,.06,1),(1,.84,.55,1),1.8)
    c.set_source_rgba(1,1,1,.85);c.set_line_width(1.8);c.set_line_cap(C.LINE_CAP_ROUND)
    for x in(16,23,30):c.move_to(x,12);c.curve_to(x-4,8,x+4,7,x,3)
    c.stroke()
def crown(c):
    ell(c,24,25,23,22);paint(c,rad(24,25,23,[(0,(1,1,1,.8)),(1,(.5,.9,1,0))]))
    c.move_to(6,14);c.line_to(15,24);c.line_to(24,7);c.line_to(33,24);c.line_to(42,14);c.line_to(38,40);c.line_to(10,40);c.close_path();c.set_line_join(C.LINE_JOIN_ROUND)
    paint(c,lin(6,8,42,40,[(0,(1,1,1)),(.5,(.72,.95,1)),(1,(.35,.66,.90))]),(.06,.22,.42,1),2)
    c.rectangle(10.5,34,27,5);paint(c,(.20,.50,.78,1))
    for x,y,q in((6,13,(1,.3,.35,1)),(24,6,(1,.85,.2,1)),(42,13,(.35,.9,.4,1))):ell(c,x,y,3.4,3.4);paint(c,q,(.06,.22,.42,1),1)
def zipb(c):
    shade(c);c.move_to(5,12);c.line_to(18,12);c.line_to(22,16);c.line_to(43,16);c.line_to(43,41);c.line_to(5,41);c.close_path();c.set_line_join(C.LINE_JOIN_ROUND)
    paint(c,lin(0,12,0,41,[(0,(1,.96,.80)),(1,(.86,.72,.46))]),(.36,.24,.10,1))
    c.rectangle(21,16,6,16);paint(c,(.35,.36,.42,1))
    for y in range(17,31,4):
        c.rectangle(21,y,3,2);c.rectangle(24,y+2,3,2)
    c.set_source_rgb(.95,.96,1);c.fill();rr(c,20,30,8,9,2);paint(c,(.92,.25,.25,1),(.36,.05,.05,1),1)
    c.move_to(40,16);c.curve_to(42,9,38,9,40,5);c.set_source_rgb(.55,.40,.25);c.set_line_width(2);c.stroke();ell(c,40,5,5,5);paint(c,rad(40,5,5,[(0,(1,1,.8)),(.5,(1,.7,.1,.9)),(1,(1,.3,0,0))]))
PIECES=[phone,chip,floppy,bolt,joy,mug,crown,zipb]
def firefly(c,horiz=True):  # overlay marker on a piece: line clear
    c.save()
    if not horiz: c.translate(24,24);c.rotate(pi/2);c.translate(-24,-24)
    for x,d in((6,-1),(42,1)):
        ell(c,x,24,8,8);paint(c,rad(x,24,8,[(0,(1,1,.6,.95)),(1,(1,.9,.2,0))]))
        c.move_to(x+4*d,24);c.line_to(x-3*d,18.5);c.line_to(x-3*d,29.5);c.close_path();paint(c,(1,1,.85,1),(.45,.28,.02,1),1.2)
    c.restore()
def tile(c,x,y,lit,alt):
    if lit: st=[(0,(.34,.40,.78) if alt else (.30,.35,.72)),(1,(.17,.17,.50))]
    else:   st=[(0,(.13,.09,.22) if alt else (.11,.08,.19)),(1,(.07,.05,.14))]
    c.rectangle(x,y,48,48);paint(c,rad(x+24,y+24,34,st))
    c.rectangle(x+.5,y+.5,47,47);c.set_line_width(1);c.set_source_rgba(*((.60,.75,1,.6) if lit else (.32,.24,.46,.6)));c.stroke()
def swamp(c,w,h,water=0):   # dusk skyline
    c.rectangle(0,0,w,h);paint(c,lin(0,0,0,300,[(0,(.10,.07,.28)),(.4,(.38,.14,.46)),(.72,(.90,.34,.42)),(1,(1,.72,.38))]))
    r=random.Random(4)
    for _ in range(60):
        c.rectangle(r.randrange(w),r.randrange(110),1,1);c.set_source_rgba(1,1,.9,r.uniform(.3,.9));c.fill()
    for base,col,lo,hi,win in((h,(.36,.15,.38),130,205,0),(h,(.13,.07,.24),60,135,1)):
        x=-6
        while x<w:
            bw=r.randrange(34,72);bh=r.randrange(lo,hi);c.rectangle(x,base-bh,bw,bh);c.set_source_rgb(*col);c.fill()
            if r.random()<.5:c.rectangle(x+bw//2,base-bh-14,2,14);c.fill()
            if win:
                for yy in range(base-bh+8,h-6,12):
                    for xx in range(x+6,x+bw-6,10):
                        if r.random()<.42:c.rectangle(xx,yy,4,6);c.set_source_rgb(*r.choice(((1,.84,.42),(1,.72,.36),(.55,.90,1))));c.fill()
            x+=bw+r.randrange(0,5)
    c.set_source_rgb(.05,.03,.12)
    for x in(40,600):
        c.rectangle(x-3,120,6,h);c.fill();c.rectangle(x-30,134,60,5);c.fill();c.rectangle(x-22,150,44,4);c.fill()
        for q in(-27,-10,8,24):c.rectangle(x+q,128,3,7);c.fill()
    c.set_line_width(1.2)
    for q in(-26,-9,9,25):
        c.move_to(40+q,129);c.curve_to(220,178+q*.3,420,178+q*.3,600+q,129)
        c.move_to(40+q,129);c.line_to(-10,136);c.move_to(600+q,129);c.line_to(650,136)
    c.stroke()
def glow(c,x,y,r=12):
    ell(c,x,y,r,r);paint(c,rad(x,y,r,[(0,(1,1,.55,.9)),(.25,(.95,1,.35,.45)),(1,(.8,1,.2,0))]));ell(c,x,y,1.7,1.7);paint(c,(1,1,.9,1))
def panel(c,x,y,w,h):
    c.rectangle(x,y,w,h);c.set_source_rgba(.07,.045,.15,.92);c.fill()
    c.rectangle(x+1,y+1,w-2,h-2);c.set_line_width(2);c.set_source_rgb(.20,.30,.62);c.stroke()
    c.rectangle(x+3.5,y+3.5,w-7,h-7);c.set_line_width(1);c.set_source_rgb(.45,.80,1);c.stroke()
def spr(c,fn,x,y,s=1):
    c.save();c.translate(x,y);c.scale(s,s);fn(c);c.restore()
