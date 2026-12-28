from draw2 import *
COL=[((1,.62,.55),(.90,.10,.14),(.36,.01,.06)),((.72,1,.55),(.12,.68,.22),(.01,.26,.09)),((.60,.86,1),(.10,.40,.95),(.02,.10,.42)),((1,1,.70),(.98,.80,.08),(.56,.32,.01)),((.96,.72,1),(.66,.20,.90),(.24,.03,.38)),((1,.84,.56),(1,.48,.05),(.46,.16,.01))]
def marble(k):
    a,b,d=COL[k]
    def f(c):
        ell(c,26,42,15,4);paint(c,(.10,.04,.01,.5))
        ell(c,24,23,19,19);paint(c,rad(24,23,21,[(0,a),(.5,b),(1,d)],19,17),(*[v*.7 for v in d],1),1.5)
        # each colour has its own glass pattern so it can be told apart without colour
        c.save();ell(c,24,23,18,18);c.clip();c.new_path();c.set_source_rgba(1,1,1,.62);c.set_line_width(3.4);c.set_line_cap(C.LINE_CAP_ROUND)
        if k==0:
            c.move_to(8,32);c.curve_to(18,14,30,36,41,16);c.stroke()
        elif k==1:
            for q in(-6,5):c.move_to(10,24+q);c.curve_to(18,30+q,30,30+q,38,24+q)
            c.stroke()
        elif k==2:
            c.save();c.translate(24,24);c.rotate(-.7);c.move_to(-14,0);c.curve_to(-5,-9,5,-9,14,0);c.curve_to(5,9,-5,9,-14,0);c.restore();c.fill()
        elif k==3:
            for x,y in((17,26),(28,20),(31,31),(22,35)):ell(c,x,y,2.8,2.8);c.fill()
        elif k==4:
            for i in range(3):
                t=i*2*pi/3-.5;c.move_to(24,24);c.curve_to(24+8*math.cos(t+.8),24+8*math.sin(t+.8),24+12*math.cos(t+.4),24+12*math.sin(t+.4),24+13*math.cos(t),24+13*math.sin(t))
            c.stroke()
        else:
            c.arc(24,25,9,0,2*pi);c.stroke()
        c.restore();ell(c,17,13,5.5,3.4,-.5);paint(c,(1,1,1,.9))
        c.arc(24,23,15.5,.5,1.5);c.set_source_rgba(*a,.6);c.set_line_width(2);c.stroke()
    return f
MAR=[marble(k) for k in range(6)]
def wood(c,x,y,w,h,seed=3):
    c.save();c.rectangle(x,y,w,h);c.clip();c.set_source(lin(0,y,0,y+h,[(0,(.50,.29,.15)),(1,(.34,.18,.09))]));c.paint();r=random.Random(seed)
    for yy in range(int(y),int(y+h),4):
        c.move_to(x,yy);c.curve_to(x+w*.3,yy+r.uniform(-4,4),x+w*.7,yy+r.uniform(-4,4),x+w,yy);c.set_source_rgba(*((.18,.08,.03) if r.random()<.6 else (.72,.46,.26)),r.uniform(.12,.4));c.set_line_width(1);c.stroke()
    c.restore()
WARM=(255,218,140);CREAM=(250,238,214);TAN=(200,164,120)
def mpanel(c,x,y,w,h):
    c.rectangle(x,y,w,h);c.set_source_rgba(.12,.06,.03,.90);c.fill();c.rectangle(x+1.5,y+1.5,w-3,h-3);c.set_line_width(2);c.set_source_rgb(.80,.56,.28);c.stroke()
def marbles():
    s,c=surf(W,H);wood(c,0,0,W,H)
    c.rectangle(BX-4,BY-4,392,344);c.set_source_rgb(.16,.08,.03);c.fill();wood(c,BX,BY,384,336,9)
    for y in range(7):
        for x in range(8):
            X,Y=BX+x*48,BY+y*48;ell(c,X+24,Y+24,22,22)
            paint(c,rad(X+24,Y+28,24,[(0,(.36,.20,.10)),(1,(.15,.07,.03))]));spr(c,MAR[G[y][x]],X,Y)
    for (x,y),col in(((4,3),(1,1,1)),((4,2),(1,.85,.3))):
        c.rectangle(BX+x*48+1.5,BY+y*48+1.5,45,45);c.set_line_width(3);c.set_source_rgb(*col);c.stroke()
    mpanel(c,408,28,224,344);im=toimg(s)
    text(im,8,6,'BBS MATCH UP',WARM);text(im,120,6,'Marble Mode',CREAM)
    text(im,424,42,'SCORE',TAN);text(im,520,38,'7,340',WARM,2)
    for i,(a,b) in enumerate((('Your best','11,280'),('Marbles cleared','367'),('Longest chain','x4'),('Swaps open now',str(OPEN)))):
        y=80+i*22;text(im,424,y,a,TAN);text(im,616-8*len(b),y,b,CREAM)
    text(im,424,182,'HOW IT WORKS',WARM)
    for i,a in enumerate(('Every swap must match.','No move limit.','No power pieces.','Game ends when no swap','is left on the board.')):text(im,424,202+i*18,a,CREAM)
    for x,y,k,a in((424,308,'Arrows',' move'),(544,308,'Spc',' swap'),(424,328,'H',' hint'),(544,328,'Q',' quit'),(424,348,'M',' sound:on')):
        text(im,x,y,k,WARM);text(im,x+8*len(k),y,a,CREAM)
    return im
def count():
    n=0
    def hit(g):return any(g[y][x]==g[y][x+1]==g[y][x+2] for y in range(7) for x in range(6)) or any(g[y][x]==g[y+1][x]==g[y+2][x] for y in range(5) for x in range(8))
    for y in range(7):
        for x in range(8):
            for dx,dy in((1,0),(0,1)):
                if x+dx<8 and y+dy<7:
                    g=[r[:] for r in G];g[y][x],g[y+dy][x+dx]=g[y+dy][x+dx],g[y][x];n+=hit(g)
    return n
OPEN=count();
def modes():
    s,c=surf(W,H);swamp(c,W,H);c.rectangle(0,0,W,H);c.set_source_rgba(.05,.03,.12,.35);c.fill()
    logo(c,'Pick a game',320,56,42)
    panel(c,28,76,284,264);panel(c,328,76,284,264)
    c.rectangle(327,75,286,266);c.set_line_width(4);c.set_source_rgb(1,.85,.3);c.stroke()
    for i,f in enumerate(PIECES[:4]):tile(c,74+i*48,118,i%2,0);spr(c,f,74+i*48,118)
    wood(c,374,118,192,48,9)
    for i,k in enumerate((0,1,2,3)):spr(c,MAR[k],374+i*48,118)
    im=toimg(s)
    for x,k,n,ls in((28,'1','LEVELS',('Light the whole board','Limited moves','Power pieces','Tech icons or candy icons')),(328,'2','MARBLE MODE',('Match for points','No move limit','Swaps must make a match','Ends when none are left'))):
        ctr(im,x+142,90,f'{k}  {n}',GOLD)
        for i,l in enumerate(ls):text(im,x+40,184+i*22,l,PALE)
        text(im,x+40,292,'Top score',DIM);text(im,x+40,310,'PHONE PHREAK  412,700' if k=='1' else 'MODEM MAGGIE   18,960',GOLD)
    text(im,120,354,'1-2',GOLD);text(im,144,354,' or arrows',PALE);text(im,272,354,'Enter',GOLD);text(im,312,354,' start',PALE);text(im,424,354,'Esc',GOLD);text(im,448,354,' back',PALE);return im
