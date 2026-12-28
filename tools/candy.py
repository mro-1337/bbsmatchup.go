from art import *
def cane(c):
    shade(c)
    def path():
        c.move_to(19,42);c.line_to(19,17);c.curve_to(19,4,37,4,37,17);c.line_to(37,20)
    c.set_line_cap(C.LINE_CAP_ROUND)
    path();c.set_source_rgb(.40,.02,.08);c.set_line_width(12);c.stroke()
    path();c.set_source_rgb(1,.97,.95);c.set_line_width(9);c.stroke()
    path();c.set_source_rgb(.93,.10,.17);c.set_line_width(9);c.set_line_cap(C.LINE_CAP_BUTT);c.set_dash([6.5,4.5],3);c.stroke();c.set_dash([])
    c.move_to(17,40);c.line_to(17,17);c.curve_to(17,11,21,8,26,8);c.set_source_rgba(1,1,1,.75);c.set_line_width(1.5);c.stroke()
def gummy(c):
    shade(c);g=lambda x,y,r:rad(x,y,r*1.25,[(0,(.75,1,.50)),(.5,(.28,.84,.26)),(1,(.05,.46,.16))],x-r*.35,y-r*.4);e=(.02,.26,.08,1)
    for x,y,rx,ry in((15,8,4.5,4.5),(33,8,4.5,4.5),(15,39,6,5),(33,39,6,5),(11,26,5,4.5),(37,26,5,4.5),(24,30,12,12),(24,14,11.5,10)):
        ell(c,x,y,rx,ry);paint(c,g(x,y,max(rx,ry)),e)
    ell(c,24,18,4.5,3.2);paint(c,(.80,1,.62,1));ell(c,24,16.8,1.7,1.2);paint(c,e)
    for x in(19.5,28.5):ell(c,x,12.5,1.5,1.9);paint(c,e)
    ell(c,20,27,3,4,.4);paint(c,(1,1,.85,.55))
def wrapped(c):
    shade(c);e=(.03,.07,.34,1);c.save();c.translate(24,24);c.rotate(-.45);c.scale(.9,.95)
    for s in(-1,1):
        c.move_to(s*10,0);c.line_to(s*22,-10);c.line_to(s*20,-3);c.line_to(s*23,0);c.line_to(s*20,3);c.line_to(s*22,10);c.close_path();paint(c,lin(s*9,0,s*22,0,[(0,(.10,.34,.86)),(1,(.60,.88,1))]),e)
    rr(c,-13,-11,26,22,9);c.save();c.clip_preserve();c.set_source(lin(0,-11,0,11,[(0,(.45,.80,1)),(.5,(.12,.46,.98)),(1,(.05,.20,.72))]));c.paint()
    c.new_path();c.set_source_rgba(1,1,1,.92);c.set_line_width(4)
    for x in(-9,1,11):c.move_to(x-4,13);c.line_to(x+4,-13)
    c.stroke();c.restore();rr(c,-13,-11,26,22,9);c.set_source_rgba(*e);c.set_line_width(1.7);c.stroke()
    ell(c,-4,-7,6,1.8);paint(c,(1,1,1,.8));c.restore()
def corn(c):
    shade(c)
    def p():
        c.move_to(24,4);c.curve_to(30,4,43,32,42,38);c.curve_to(41,44,7,44,6,38);c.curve_to(5,32,18,4,24,4);c.close_path()
    p();c.save();c.clip_preserve();c.set_source(lin(6,0,42,0,[(0,(1,.95,.35)),(.5,(1,.86,.10)),(1,(.93,.62,.02))]));c.paint();c.new_path()
    c.rectangle(0,0,48,15);c.set_source_rgb(1,1,.96);c.fill();c.rectangle(0,15,48,12);c.set_source(lin(12,0,36,0,[(0,(1,.70,.25)),(1,(.95,.45,.05))]));c.fill()
    c.restore();p();c.set_source_rgb(.45,.20,.01);c.set_line_width(1.8);c.stroke();ell(c,16,30,2.2,7,.32);paint(c,(1,1,1,.7))
def lolly(c):
    shade(c);c.move_to(24,24);c.line_to(24,45);c.set_line_cap(C.LINE_CAP_ROUND);c.set_source_rgb(.28,.12,.40);c.set_line_width(5.5);c.stroke_preserve();c.set_source_rgb(1,.97,1);c.set_line_width(3);c.stroke()
    ell(c,24,18,15.5,15.5);paint(c,rad(24,18,16,[(0,(.92,.58,1)),(1,(.55,.12,.82))]),(.24,.03,.38,1),2)
    # pinwheel wedges rather than a spiral
    for i in range(6):
        a=i*pi/3;c.move_to(24,18);c.curve_to(24+9*math.cos(a+.7),18+9*math.sin(a+.7),24+13*math.cos(a+.4),18+13*math.sin(a+.4),24+14.3*math.cos(a),18+14.3*math.sin(a))
        c.arc(24,18,14.3,a,a+.52);c.curve_to(24+12*math.cos(a+1),18+12*math.sin(a+1),24+8*math.cos(a+1.2),18+8*math.sin(a+1.2),24,18);c.close_path();paint(c,(1,.90,1,.95))
    ell(c,18,9,4.5,2,-.5);paint(c,(1,1,1,.85))
def pop(c):
    shade(c);rr(c,21,32,6,14,2.5);paint(c,lin(21,0,27,0,[(0,(1,.88,.62)),(1,(.76,.55,.30))]),(.35,.18,.05,1),1.4)
    def p():
        c.new_path();c.move_to(11,35);c.line_to(11,16);c.curve_to(11,-1,37,-1,37,16);c.line_to(37,31);c.curve_to(37,37,32,35,32,35);c.close_path()
    p();paint(c,lin(11,0,37,0,[(0,(1,.74,.32)),(.45,(1,.50,.08)),(1,(.78,.28,.02))]),(.36,.12,.01,1),1.8)
    for x in(19,29):c.move_to(x,14);c.line_to(x,28)
    c.set_line_cap(C.LINE_CAP_ROUND);c.set_source_rgb(.76,.28,.02);c.set_line_width(3);c.stroke()
    c.move_to(14.5,26);c.line_to(14.5,15);c.curve_to(15,10,17,8,20,6.5);c.set_source_rgba(1,1,.92,.85);c.set_line_width(2);c.stroke()
CANDY=[cane,gummy,wrapped,corn,lolly,pop]
def cupcake(c):   # clears one kind
    ell(c,24,25,23,22);paint(c,rad(24,25,23,[(0,(1,1,1,.8)),(1,(1,.6,.8,0))]))
    c.move_to(11,27);c.line_to(37,27);c.line_to(33,44);c.line_to(15,44);c.close_path();paint(c,lin(11,0,37,0,[(0,(.55,.95,.95)),(1,(.12,.58,.68))]),(.02,.25,.32,1))
    for x in(18,24,30):c.move_to(x,28);c.line_to(24+(x-24)*.75,43)
    c.set_source_rgba(1,1,1,.7);c.set_line_width(1.5);c.stroke()
    for y,rx,ry in((25,17,6.5),(18,13,6),(12,8.5,5)):
        ell(c,24,y,rx,ry);paint(c,rad(24,y,rx*1.2,[(0,(1,.92,.96)),(.6,(1,.62,.80)),(1,(.90,.30,.56))],18,y-3),(.45,.07,.24,1),1.4)
    ell(c,24,6,4,4);paint(c,rad(24,6,5,[(0,(1,.95,.5)),(1,(.95,.62,.05))],22.5,4.5),(.45,.22,.02,1),1.2)
def popcorn(c):   # 3x3 burst
    shade(c);r=random.Random(5)
    for x,y in((13,17),(35,17),(19,11),(29,11),(24,16),(24,6),(9,9),(39,8)):
        for dx,dy in((-3,1),(3,1),(0,-3)):ell(c,x+dx,y+dy,3.6,3.4);paint(c,(1,.95,.72,1),(.55,.36,.08,1),1)
        ell(c,x,y,2.6,2.4);paint(c,(1,.80,.30,1))
    c.move_to(9,20);c.line_to(39,20);c.line_to(35,44);c.line_to(13,44);c.close_path();c.save();c.clip_preserve();c.set_source_rgb(.98,.97,1);c.paint();c.new_path()
    for i in(-2,0,2):
        c.move_to(24+i*7.4-3.6,20);c.line_to(24+i*7.4+3.6,20);c.line_to(24+i*5.6+2.7,44);c.line_to(24+i*5.6-2.7,44);c.close_path()
    c.set_source_rgb(.12,.62,.70);c.fill();c.restore();c.move_to(9,20);c.line_to(39,20);c.line_to(35,44);c.line_to(13,44);c.close_path();c.set_source_rgb(.03,.22,.28);c.set_line_width(1.8);c.stroke()
CANDY+=[cupcake,popcorn]
