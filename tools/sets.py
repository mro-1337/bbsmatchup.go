from draw2 import *
from marble import MAR
R_,G_,B_,Y_,P_,O_=[((1,.62,.55),(.93,.15,.18),(.55,.02,.10)),((.70,1,.50),(.18,.74,.26),(.03,.38,.16)),((.60,.90,1),(.13,.48,.97),(.05,.18,.66)),((1,1,.72),(1,.85,.15),(.90,.52,.03)),((.96,.76,1),(.70,.28,.94),(.36,.06,.58)),((1,.84,.50),(1,.52,.10),(.70,.25,.02))]
def dk(p):return tuple(v*.45 for v in p[2])+(1,)
def V(p,a=4,b=44):return lin(10,a,36,b,[(0,p[0]),(.45,p[1]),(1,p[2])])
def E(c,p,x,y,rx,ry,a=0):ell(c,x,y,rx,ry,a);paint(c,rad(x,y,max(rx,ry)*1.25,[(0,p[0]),(.5,p[1]),(1,p[2])],x-rx*.3,y-ry*.4),dk(p),1.6)
def poly(c,pts,src,ed,w=1.6):
    c.set_line_join(C.LINE_JOIN_ROUND);c.move_to(*pts[0]);[c.line_to(*q) for q in pts[1:]];c.close_path();paint(c,src,ed,w)
def dot(c,x,y,r,col=(.05,.04,.12,1)):ell(c,x,y,r,r);paint(c,col)
def ln(c,pts,col,w=2):
    c.set_line_cap(C.LINE_CAP_ROUND);c.move_to(*pts[0]);[c.line_to(*q) for q in pts[1:]];c.set_source_rgba(*col);c.set_line_width(w);c.stroke()
def eyes(c,x,y,d,r=2.8):
    for s in(-1,1):dot(c,x+s*d,y,r,(1,1,1,1));dot(c,x+s*d,y+.4,r*.55)
def star(c,x,y,r,k,n=5,rot=-pi/2):return [(x+(r if i%2==0 else r*k)*math.cos(rot+i*pi/n),y+(r if i%2==0 else r*k)*math.sin(rot+i*pi/n)) for i in range(2*n)]
W1=(1,1,1,.8)
# SPACE
def rocket(c):
    shade(c);poly(c,[(18,36),(24,47),(30,36)],(1,.75,.15,1),(.6,.2,0,1))
    for s in(-1,1):poly(c,[(24+s*7,24),(24+s*16,38),(24+s*7,36)],V(R_),dk(R_))
    c.move_to(24,2);c.curve_to(36,11,35,28,31,37);c.line_to(17,37);c.curve_to(13,28,12,11,24,2);c.close_path();paint(c,lin(14,0,34,0,[(0,R_[0]),(.4,R_[1]),(1,R_[2])]),dk(R_))
    E(c,B_,24,18,5,5);ln(c,[(18,32),(30,32)],W1)
def ufo(c):
    shade(c);ell(c,24,20,11,12);paint(c,(.80,1,.95,1),dk(G_));dot(c,24,17,5,(.25,.75,.35,1));dot(c,22,16,1.4);dot(c,26,16,1.4)
    E(c,G_,24,28,21,9)
    for x in(10,19,29,38):dot(c,x,30-abs(x-24)*.12,2,(1,1,.6,1))
def globe(c):
    shade(c);E(c,B_,24,23,18,18);c.save();ell(c,24,23,17,17);c.clip();c.new_path()
    for x,y,rx,ry in((16,14,8,6),(32,24,8,9),(18,34,6,5)):ell(c,x,y,rx,ry);paint(c,(.80,.97,1,.75))
    c.restore()
def starr(c):shade(c);poly(c,star(c,24,24,21,.48),V(Y_),dk(Y_),2);eyes(c,24,23,4,2.4)
def ringed(c):
    shade(c)
    def ring(a,b):c.save();c.translate(24,24);c.rotate(-.35);c.scale(21,7);c.arc(0,0,1,a,b);c.restore();c.set_source_rgb(*dk(P_)[:3]);c.set_line_width(5);c.stroke_preserve();c.set_source_rgb(1,.86,1);c.set_line_width(2.8);c.stroke()
    ring(pi,2*pi);E(c,P_,24,24,13,13);ring(0,pi)
def comet(c):
    shade(c)
    for d,w in((0,1),(6,.8),(-6,.8)):c.move_to(30+d*.7,32+d*.7*-1);c.line_to(6+d,6-d) if 0 else None;c.new_path()
    poly(c,[(4,4),(24,14),(12,4),(33,18),(20,36),(6,14),(14,28)],lin(4,4,28,30,[(0,(1,.95,.5)),(1,O_[1])]),dk(O_));E(c,O_,30,31,12.5,12.5);dot(c,34,35,2.4,(.8,.32,.03,1));dot(c,27,36,1.8,(.8,.32,.03,1))
# OCEAN
def crab(c):
    shade(c)
    for s in(-1,1):
        for q in(0,1,2):ln(c,[(24+s*10,30+q*3),(24+s*(20-q*2),33+q*4)],dk(R_),2.6)
        ln(c,[(24+s*11,25),(24+s*18,17)],dk(R_),4);E(c,R_,24+s*17,12,5.5,6.5);poly(c,[(24+s*17,12),(24+s*15,3),(24+s*20,4)],(.1,.06,.2,1),None);ln(c,[(24+s*5,21),(24+s*5,15)],dk(R_),2)
    E(c,R_,24,29,14,10);eyes(c,24,15,5);c.arc(24,29,5,.4,pi-.4);c.set_source_rgb(*dk(R_)[:3]);c.set_line_width(1.6);c.stroke()
def turtle(c):
    shade(c);L=((.85,1,.65),(.55,.86,.40),(.25,.58,.22))
    for x,y in((9,15),(9,36),(34,12),(34,39)):E(c,L,x,y,5.5,4)
    E(c,L,41,25,6,5.5);dot(c,43,23.5,1.5);E(c,G_,22,25,16,14)
    poly(c,star(c,22,25,8,.87,3,0),(.72,1,.55,.75),dk(G_),1.2)
    for a in range(6):ln(c,[(22+8*math.cos(a*pi/3),25+8*math.sin(a*pi/3)),(22+14*math.cos(a*pi/3),25+12.5*math.sin(a*pi/3))],dk(G_),1.2)
def fish(c):
    shade(c);poly(c,[(14,24),(2,12),(5,24),(2,36)],V(B_),dk(B_));poly(c,[(20,14),(28,5),(34,14)],V(B_),dk(B_));E(c,B_,27,24,17,12.5)
    for x in(20,27):c.arc(x-6,24,8,-.9,.9);c.set_source_rgba(1,1,1,.6);c.set_line_width(2);c.stroke()
    dot(c,37,20,3.4,(1,1,1,1));dot(c,38,20,1.8)
def shell(c):
    shade(c);c.move_to(24,42);c.curve_to(2,34,2,8,24,6);c.curve_to(46,8,46,34,24,42);c.close_path();paint(c,V(Y_),dk(Y_))
    for x in(10,17,24,31,38):ln(c,[(24,39),(x,12+abs(x-24)*.45)],(.72,.42,.03,.8),1.5)
    poly(c,[(16,38),(32,38),(29,44),(19,44)],V(Y_),dk(Y_))
def octo(c):
    shade(c)
    for i,x in enumerate((8,16,32,40)):
        c.move_to(24+(x-24)*.5,27);c.curve_to(x,30,x+(3 if x>24 else -3),36,x,42);c.set_line_cap(C.LINE_CAP_ROUND);c.set_source_rgb(*dk(P_)[:3]);c.set_line_width(7);c.stroke_preserve();c.set_source_rgb(*P_[1]);c.set_line_width(4.4);c.stroke()
    E(c,P_,24,19,15,15.5);eyes(c,24,20,5.5,3.4);c.arc(24,26,3,.2,pi-.2);c.set_source_rgb(*dk(P_)[:3]);c.set_line_width(1.6);c.stroke()
def sfish(c):
    shade(c);p=star(c,24,25,20,.45);c.set_line_join(C.LINE_JOIN_ROUND);c.move_to(*p[0]);[c.line_to(*q) for q in p[1:]];c.close_path();c.set_source_rgb(*dk(O_)[:3]);c.set_line_width(7);c.stroke_preserve();c.set_source(V(O_));c.set_line_width(4);c.stroke_preserve();c.fill()
    for i in range(5):
        a=-pi/2+i*2*pi/5
        for r in(8,14):dot(c,24+r*math.cos(a),25+r*math.sin(a),1.6,(1,.93,.72,1))
# GARDEN
def stem(c,y=26):ln(c,[(24,y),(24,44)],(.10,.45,.14,1),3.4);poly(c,[(24,42),(33,32),(35,37)],(.25,.75,.28,1),(.04,.28,.08,1),1.2)
def tulip(c):shade(c);stem(c);poly(c,[(10,7),(17,14),(24,4),(31,14),(38,7),(37,24),(30,31),(18,31),(11,24)],V(R_,4,34),dk(R_),1.8);ln(c,[(16,16),(17,24)],W1,2.4)
def cactus(c):
    shade(c)
    for pts in([(24,34),(24,10)],[(24,26),(11,26),(11,17)],[(24,22),(37,22),(37,13)]):ln(c,pts,dk(G_),12 if pts[0][1]==34 else 9)
    for pts in([(24,34),(24,10)],[(24,26),(11,26),(11,17)],[(24,22),(37,22),(37,13)]):ln(c,pts,G_[1]+(1,),9 if pts[0][1]==34 else 6)
    ln(c,[(22,32),(22,10)],G_[0]+(.8,),2);poly(c,[(12,33),(36,33),(33,45),(15,45)],(.80,.92,.70,1),dk(G_))
def bfly(c):
    shade(c)
    for s in(-1,1):E(c,B_,24+s*11,17,11,10.5,s*.4);E(c,B_,24+s*9,33,8,8);dot(c,24+s*12,16,4,(.85,.98,1,.9));dot(c,24+s*10,33,2.8,(.85,.98,1,.9));ln(c,[(24,14),(24+s*6,4)],(.62,.82,1,1),1.6)
    ell(c,24,25,2.8,13);paint(c,(.70,.88,1,1),(.04,.08,.3,1),1.3)
def sunfl(c):
    shade(c)
    for i in range(12):a=i*pi/6;ell(c,24+14*math.cos(a),23+14*math.sin(a),7,4,a);paint(c,Y_[1]+(1,),dk(Y_),1.2)
    ell(c,24,23,9.5,9.5);paint(c,rad(24,23,10,[(0,(.62,.36,.12)),(1,(.32,.15,.04))]),(.2,.08,.02,1))
def grapes(c):
    shade(c);ln(c,[(24,12),(26,3)],(.35,.22,.08,1),3)
    for y,xs in((14,(12,24,36)),(22,(18,30)),(30,(15,24,33)),(38,(20,28)),(43,(24,))):
        for x in xs:E(c,P_,24+(x-24)*.92,y,6.2,5.8)
    poly(c,[(25,8),(36,3),(40,9),(31,12)],(.35,.82,.32,1),(.04,.3,.08,1),1.2)
def carrot(c):
    shade(c)
    for a in((14,4),(24,1),(33,4)):ln(c,[(24,14),a],(.05,.35,.10,1),6);ln(c,[(24,14),a],(.30,.82,.30,1),3.4)
    c.move_to(12,15);c.curve_to(14,8,34,8,36,15);c.curve_to(36,26,28,40,24,46);c.curve_to(20,40,12,26,12,15);c.close_path();paint(c,V(O_),dk(O_),1.8)
    for q in([(14,20),(22,20)],[(27,26),(33,26)],[(18,32),(24,32)]):ln(c,q,(.70,.26,.02,1),1.6)
# MUSIC
def drum(c):
    shade(c);c.move_to(7,17);c.line_to(9,38);c.curve_to(14,45,34,45,39,38);c.line_to(41,17);c.close_path();paint(c,V(R_),dk(R_))
    ln(c,[(8,20),(16,41),(24,21),(32,41),(40,20)],(1,.9,.6,1),2);ell(c,24,17,17,6.5);paint(c,(1,.97,.90,1),dk(R_),2)
    for s in(-1,1):ln(c,[(24+s*4,16),(24+s*17,4)],(.45,.24,.08,1),3);dot(c,24+s*4,16,2.8,(.95,.75,.40,1))
def tape(c):
    shade(c);rr(c,4,10,40,29,4);paint(c,V(G_,8,40),dk(G_));rr(c,9,14,30,14,2);paint(c,(.95,1,.90,1),dk(G_),1.2)
    for x in(17,31):dot(c,x,21,4.4,(.08,.30,.14,1));dot(c,x,21,1.8,(1,1,1,1))
    poly(c,[(14,39),(17,32),(31,32),(34,39)],(.04,.34,.15,1),dk(G_),1)
def phones(c):
    shade(c);c.arc(24,24,16,pi,2*pi);c.set_source_rgb(*dk(B_)[:3]);c.set_line_width(8);c.stroke();c.arc(24,24,16,pi,2*pi);c.set_source_rgb(*B_[1]);c.set_line_width(5);c.stroke()
    for s in(-1,1):rr(c,24+s*15-6,22,12,20,5);paint(c,V(B_,20,42),dk(B_));rr(c,24+s*8-2.5,25,5,14,2);paint(c,(.80,.94,1,1),dk(B_),1.2)
def bell(c):
    shade(c);dot(c,24,41,4.5,dk(Y_));c.move_to(24,5);c.curve_to(38,7,34,26,42,36);c.line_to(6,36);c.curve_to(14,26,10,7,24,5);c.close_path();paint(c,V(Y_),dk(Y_),1.8);dot(c,24,4.5,3,dk(Y_));ln(c,[(17,14),(15,27)],W1,3)
def note(c):
    shade(c);poly(c,[(15,8),(41,3),(41,33),(36,33),(36,15),(20,18),(20,38),(15,38)],V(P_),dk(P_));E(c,P_,14,38,8,6,-.3);E(c,P_,35,33,8,6,-.3)
def guitar(c):
    shade(c);c.save();c.translate(24,24);c.rotate(.6);rr(c,-2.8,-24,5.6,24,1);paint(c,(.42,.22,.08,1),(.2,.08,.02,1),1.2);rr(c,-4.5,-25,9,7,2);paint(c,O_[0]+(1,),dk(O_),1.2);E(c,O_,0,2,9,8);E(c,O_,0,12,12.5,10.5);ell(c,0,4,7,7);paint(c,O_[1]+(1,));dot(c,0,6,4,(.28,.10,.02,1));ln(c,[(-5,15),(5,15)],(.28,.10,.02,1),2.4);ln(c,[(0,-20),(0,15)],(1,.95,.8,1),1);c.restore()
# GAME ROOM
def die(c):
    shade(c);rr(c,7,7,34,34,7);paint(c,V(R_),dk(R_),1.8)
    for x,y in((15,15),(33,15),(24,24),(15,33),(33,33)):dot(c,x,y,3.5,(1,1,1,1))
def pawn(c):
    shade(c);c.move_to(17,20);c.curve_to(20,28,14,34,11,40);c.line_to(37,40);c.curve_to(34,34,28,28,31,20);c.close_path();paint(c,V(G_),dk(G_));rr(c,8,38,32,7,3);paint(c,V(G_,36,46),dk(G_));E(c,G_,24,13,9.5,9.5);rr(c,14,20,20,4,2);paint(c,G_[0]+(1,),dk(G_),1.2)
def domino(c):
    shade(c);c.save();c.translate(24,24);c.rotate(.35);rr(c,-11,-20,22,40,4);paint(c,lin(-11,-20,11,20,[(0,B_[0]),(.5,B_[1]),(1,B_[2])]),dk(B_),1.8);ln(c,[(-8,0),(8,0)],(1,1,1,1),2)
    for x,y in((-5,-14),(5,-6),(0,-10),(-5,6),(5,6),(-5,14),(5,14)):dot(c,x,y,2.4,(1,1,1,1))
    c.restore()
def cup(c):
    shade(c)
    for s in(-1,1):c.save();c.translate(24+s*13,14);c.scale(1,1.1);c.arc(0,0,6,0,2*pi);c.restore();c.set_source_rgb(*dk(Y_)[:3]);c.set_line_width(5);c.stroke_preserve();c.set_source_rgb(*Y_[1]);c.set_line_width(2.6);c.stroke()
    poly(c,[(21,27),(27,27),(28,38),(20,38)],V(Y_),dk(Y_));rr(c,13,37,22,8,2);paint(c,(.45,.22,.06,1),dk(Y_));c.move_to(11,5);c.line_to(37,5);c.curve_to(37,22,31,30,24,30);c.curve_to(17,30,11,22,11,5);c.close_path();paint(c,V(Y_,4,30),dk(Y_),1.8);poly(c,star(c,24,15,6,.45),(1,1,.92,1),None)
def pad(c):
    shade(c);c.move_to(12,13);c.line_to(36,13);c.curve_to(45,14,48,36,43,39);c.curve_to(37,42,34,32,31,31);c.line_to(17,31);c.curve_to(14,32,11,42,5,39);c.curve_to(0,36,3,14,12,13);c.close_path();paint(c,V(P_,10,40),dk(P_),1.8)
    ln(c,[(10,21),(18,21)],(1,1,1,1),3.4);ln(c,[(14,17),(14,25)],(1,1,1,1),3.4);dot(c,32,23.5,2.6,(1,.85,.3,1));dot(c,37,18.5,2.6,(.45,1,.55,1))
def bball(c):
    shade(c);E(c,O_,24,23,18.5,18.5);c.save();ell(c,24,23,18,18);c.clip();c.new_path();k=dk(O_);ln(c,[(24,4),(24,42)],k,1.8);ln(c,[(5,23),(43,23)],k,1.8)
    for x in(2,46):c.arc(x,23,14,0,2*pi);c.set_source_rgba(*k);c.set_line_width(1.8);c.stroke()
    c.restore()
# SPORTS
def glove(c):
    shade(c);c.move_to(15,34);c.curve_to(4,26,6,5,24,5);c.curve_to(40,5,43,20,37,29);c.line_to(35,34);c.close_path();paint(c,V(R_),dk(R_),1.8)
    c.move_to(14,30);c.curve_to(3,29,4,15,12,16);c.curve_to(18,17,17,24,23,25);c.set_line_cap(C.LINE_CAP_ROUND);c.set_source_rgb(*dk(R_)[:3]);c.set_line_width(1.8);c.stroke()
    ln(c,[(22,11),(31,12)],W1,2.6);rr(c,14,33,22,11,3);paint(c,(1,.96,.92,1),dk(R_),1.8);ln(c,[(17,38.5),(33,38.5)],R_[1]+(1,),2.4)
def tennis(c):
    shade(c);T=((.88,1,.45),(.52,.86,.16),(.20,.50,.05));E(c,T,24,23,18.5,18.5);c.save();ell(c,24,23,17.6,17.6);c.clip();c.new_path()
    for x in(1,47):c.arc(x,23,15,0,2*pi);c.set_source_rgb(1,1,1);c.set_line_width(3);c.stroke()
    c.restore()
def whistle(c):
    shade(c);c.new_path();c.arc(30,28,13.5,-1.2,pi);c.line_to(16.5,24);c.line_to(3,24);c.line_to(3,12);c.line_to(35,12);c.close_path();paint(c,V(B_,8,42),dk(B_),1.8)
    dot(c,30,28,6.5,(.03,.10,.40,1));dot(c,31,29.5,3.6,(1,.85,.4,1));poly(c,[(17,12),(24,12),(22,18),(17,18)],(.03,.10,.40,1),None);ln(c,[(6,15.5),(13,15.5)],W1,2.2)
    c.new_sub_path();c.arc(38,9,4,0,2*pi);c.set_source_rgb(.85,.93,1);c.set_line_width(2.2);c.stroke()
def bowl(c):
    shade(c);E(c,P_,24,23,18.5,18.5)
    for x,y in((26,13),(33,16),(28,20)):dot(c,x,y,2.7,(.16,.02,.28,1))
    ell(c,14,17,3,6,.6);paint(c,(1,1,1,.6))
SETS=dict(TECH=PIECES[:6],CANDY=CANDY[:6],MARBLES=MAR,SPACE=[rocket,ufo,globe,starr,ringed,comet],OCEAN=[crab,turtle,fish,shell,octo,sfish],GARDEN=[tulip,cactus,bfly,sunfl,grapes,carrot],MUSIC=[drum,tape,phones,bell,note,guitar],SPORTS=[glove,tennis,whistle,cup,bowl,bball])
