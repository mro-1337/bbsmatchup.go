# Renders every picture and packs it: JPEG XL for SyncTERM, indexed pixels for sixel.
from power import *
from marble import wood
import zlib,struct,sys
OUT='../assets/'
NAMES=['TECH','CANDY','MARBLES','SPACE','OCEAN','GARDEN','MUSIC','SPORTS']
PANEL=(13,13,38)
UI=[PANEL,(255,255,255),(235,235,250),(255,214,110),(153,153,204),(153,224,82),(255,89,89),(0,0,0),(89,204,255),(255,217,77),(112,112,153),(51,77,158),(191,191,224),(51,51,89),(20,31,64),(255,140,38)]
SC={'CANDY':((.42,.10,.36),(.98,.50,.62),(1,.80,.62)),'SPACE':((.01,.01,.07),(.10,.06,.28),(.26,.10,.42)),'OCEAN':((.16,.62,.80),(.04,.30,.58),(.01,.08,.26)),'GARDEN':((.36,.70,.92),(.62,.86,.80),(.20,.46,.20)),'MUSIC':((.12,.03,.20),(.44,.07,.38),(.85,.25,.40)),'SPORTS':((.03,.20,.17),(.05,.34,.26),(.02,.14,.12))}
def scene(c,k):
    if k=='TECH':return swamp(c,W,H)
    if k=='MARBLES':return wood(c,0,0,W,H)
    a,b,d=SC[k];c.rectangle(0,0,W,H);paint(c,lin(0,0,0,H,[(0,a),(.6,b),(1,d)]));r=random.Random(6)
    for _ in range({'SPACE':170}.get(k,26)):
        x,y=r.randrange(W),r.randrange(H)
        if k=='SPACE':dot(c,x,y,r.uniform(.5,1.3),(1,1,1,r.uniform(.3,1)))
        elif k=='OCEAN':ell(c,x,y,*(2*[r.uniform(3,11)]));c.set_source_rgba(.8,1,1,.35);c.set_line_width(1.4);c.stroke()
        elif k=='CANDY':dot(c,x,y,r.uniform(8,22),(1,1,1,.13))
        elif k=='GARDEN':
            for q in range(5):dot(c,x+4*math.cos(q*1.257),y+4*math.sin(q*1.257),2.8,(1,1,1,.55))
        elif k=='MUSIC':c.move_to(x,0);c.line_to(x-70,H);c.line_to(x+70,H);c.close_path();c.set_source_rgba(1,.6,.9,.035);c.fill()
        else:poly(c,[(x,y-10),(x+8,y),(x,y+10),(x-8,y)],(1,1,.8,.09),None)
    if k=='SPACE':ell(c,650,20,90,90);paint(c,rad(650,20,90,[(0,(.9,.5,.6)),(1,(.4,.12,.4))]))
def cellpanel(c,cx,cy,w,h):
    x,y,w,h=cx*8,cy*16,w*8,h*16
    c.rectangle(x-6,y-6,w+12,h+12);c.set_source_rgb(.20,.30,.62);c.fill();c.rectangle(x-4,y-4,w+8,h+8);c.set_source_rgb(.45,.80,1);c.fill()
    c.rectangle(x-3,y-3,w+6,h+6);c.set_source_rgb(*(v/255 for v in PANEL));c.fill()
FRAME={'TECH':(.35,.62,.95),'MARBLES':(.80,.56,.28)}
def gamebg(k):
    s,c=surf(W,H);scene(c,k);c.rectangle(0,0,W,16);c.set_source_rgb(*(v/255 for v in PANEL));c.fill()
    c.rectangle(4,28,392,344);c.set_source_rgb(*FRAME.get(k,(1,.86,.42)));c.fill();c.rectangle(8,32,384,336);c.set_source_rgb(.05,.05,.1);c.fill()
    cellpanel(c,52,2,26,21);return toimg(s)
def ptile(c,k,x,y,st):  # st 0 normal 1 lit 2 water
    if k=='MARBLES':
        wood(c,x,y,48,48,9);ell(c,x+24,y+24,22.5,22.5);paint(c,rad(x+24,y+28,24,[(0,(.36,.20,.10)),(1,(.15,.07,.03))]))
        if st==1:c.rectangle(x,y,48,48);c.set_source_rgba(1,.80,.35,.42);c.fill()
    elif k=='TECH':tile(c,x,y,st==1,0)
    else:
        b=SC[k][1];m=max(b);v={0:.24,1:.80 if m<.5 else .62}.get(st,.24)
        n=[q/m for q in b] if st==1 else b
        c.rectangle(x,y,48,48);c.set_source_rgb(*((q*(.55 if st==1 else v)+.03) for q in n));c.fill();c.rectangle(x+.5,y+.5,47,47);c.set_source_rgba(1,1,1,.16 if st!=1 else .5);c.set_line_width(1);c.stroke()
def wet(c,x,y):c.rectangle(x,y,48,48);c.set_source_rgba(.10,.70,.95,.42);c.fill()
def weed(c,X,Y):
    for q in range(7):
        a=-pi/2+(q-3)*.33;x0,y0=X+24,Y+44;c.move_to(x0,y0);c.curve_to(x0+10*math.cos(a),y0-16,x0+22*math.cos(a)+3,y0+34*math.sin(a),x0+21*math.cos(a),y0+37*math.sin(a));c.set_line_cap(C.LINE_CAP_ROUND);c.set_source_rgb(.10,.18,.04);c.set_line_width(5.5);c.stroke_preserve();c.set_source_rgb(.60,.66,.16);c.set_line_width(3);c.stroke()
def atlas(k):
    s,c=surf(432,432)
    def at(col,row,f=None,st=0,fx=None):
        x,y=col*48,row*48;c.save();c.rectangle(x,y,48,48);c.clip();c.new_path();ptile(c,k,x,y,st)
        if f:c.save();c.translate(x+1.2,y+1.2);c.scale(.95,.95);f(c);c.restore()
        if fx is not None:c.save();c.translate(x,y);firefly(c,fx==0);c.restore()
        if st==2:wet(c,x,y)
        c.restore()
    for st in range(3):
        for i,f in enumerate(SETS[k]):
            for p in range(3):at(i,st*3+p,f,st,None if p==0 else p-1)
        at(6,st*3,POWER[k][0],st);at(7,st*3,POWER[k][1],st);at(8,(0,3,6)[st],None,st)
    at(8,1,lambda c:weed(c,0,0))
    def pop(c):poly(c,star(c,24,24,22,.5,8),(1,1,.75,1),(1,.65,.15,1),2.5);dot(c,24,24,7,(1,1,1,1))
    at(8,2,pop);at(8,4,pop,1)
    at(6,1,None,0,0);at(6,2,None,0,1)  # line marker alone, for the legend
    im=toimg(s)
    for i,u in enumerate((UI[1],UI[9],UI[0],UI[5],UI[8],UI[6],UI[13],UI[3])):im.paste(u,(384+i%4*12,240+i//4*12,396+i%4*12,252+i//4*12))
    for u,cx,cy in((UI[1],7,1),(UI[9],7,2),(UI[8],6,4),(UI[0],7,4)):im.paste(u,(cx*48,cy*48,cx*48+48,cy*48+48))
    return im
def ico(c,f,x,y,s):c.save();c.translate(x,y);c.scale(s,s);f(c);c.restore()
def sky(dim=.35):
    s,c=surf(W,H);swamp(c,W,H);c.rectangle(0,0,W,H);c.set_source_rgba(.05,.03,.12,dim);c.fill();return s,c
def foot(c,cx,w):c.rectangle(cx*8-6,22*16-3,w*8+12,22);c.set_source_rgb(*(v/255 for v in PANEL));c.fill()
def screens():
    o={}
    s,c=surf(W,H);swamp(c,W,H);logo(c,'BBS Match Up',320,94,66)
    for i,x in enumerate((92,170,248,326,404,482)):ico(c,PIECES[i],x,262,1.35)
    cellpanel(c,19,8,42,7);foot(c,14,52);o['title']=toimg(s)
    s,c=sky();logo(c,'Pick a game',320,54,40);cellpanel(c,4,5,34,15);cellpanel(c,42,5,34,15)
    for i in range(4):tile(c,72+i*48,112,i%2,0);ico(c,PIECES[i],72+i*48,112,1)
    wood(c,376,112,192,48,9)
    for i in range(4):ico(c,MAR[i],376+i*48,112,1)
    foot(c,14,52);o['pick']=toimg(s)
    s,c=sky();logo(c,'Level List',320,46,36);cellpanel(c,2,4,76,17)
    for i,k in enumerate(NAMES):
        for j,f in enumerate(SETS[k]):ico(c,f,176+j*30,64+i*32+1,.62)
    foot(c,8,64);o['levels']=toimg(s)
    s,c=sky();logo(c,'Choose your icons',320,46,34);cellpanel(c,2,4,76,17)
    for i,k in enumerate(NAMES):
        for j,f in enumerate(SETS[k]+POWER[k]):ico(c,f,208+j*36+(16 if j>5 else 0),80+i*32+1,.62)
    foot(c,8,64);o['icons']=toimg(s)
    s,c=sky();logo(c,'High Scores',320,52,40);cellpanel(c,3,5,34,15);cellpanel(c,41,5,36,15);foot(c,14,52);o['scores']=toimg(s)
    for n,t in(('win','Connected!'),('lose','No Carrier')):
        s,c=sky();logo(c,t,158,64,40);cellpanel(c,2,6,36,16);cellpanel(c,41,2,37,20);o[n]=toimg(s)
    s,c=sky();logo(c,'How to play',320,46,36);cellpanel(c,2,4,76,17);foot(c,14,52);o['rules']=toimg(s)
    return o
def jx(im,d):  # effort 4: higher settings use JPEG XL 'patches', which some decoders lack
    return ic.jpegxl_encode(np.array(im),distance=d,effort=4)
CODES=[r*9+k for r in range(9) for k in range(6)]+[r*9+k for r in(0,3,6) for k in(6,7,8)]+[17,26,44]
def pix(name,ims,weights):
    # one shared palette: 16 interface colours + 224 taken from the pictures
    big=Image.new('RGB',(sum(i.width*w for i,w in zip(ims,weights)),max(i.height for i in ims)));x=0
    for i,w in zip(ims,weights):
        for _ in range(w):big.paste(i,(x,0));x+=i.width
    q=big.quantize(224,method=Image.Quantize.MAXCOVERAGE,kmeans=3);pal=q.getpalette()[:672];pal+= [0]*(672-len(pal))
    full=[v for u in UI for v in u]+pal;full=[round(v*100/255) for v in full]
    pi_=Image.new('P',(1,1));pi_.putpalette([round(v*255/100) for v in full]+[0]*48)
    d=bytes(full)
    for i in ims:
        a=np.array(i.quantize(palette=pi_,dither=0));a[a>=240]=7;d+=struct.pack('<HH',i.width,i.height)+a.tobytes()
    open(OUT+name+'.pix','wb').write(zlib.compress(d,9))
if __name__=='__main__':
    tot=0
    for k in NAMES:
        b,a=gamebg(k),atlas(k);n=k.lower()
        for f,i,d in((n+'_bg',b,1.0),(n+'_ic',a,.7)):
            j=jx(i,d);tot+=len(j);open(OUT+f+'.jxl','wb').write(j);print(f,len(j))
        # the same icons one file each, for terminals that cannot paste from a sheet
        t=b''
        for q in CODES:
            j=jx(a.crop((q%9*48,q//9*48,q%9*48+48,q//9*48+48)),.7);t+=struct.pack('<HH',q,len(j))+j
        open(OUT+n+'.tiles','wb').write(t);print(n,'tiles',len(t));tot+=len(t)
        pix(n,[b,a],[1,3]);a.save('/tmp/atlas_%s.png'%n);b.save('/tmp/bg_%s.png'%n)
    S=screens()
    for n in S:j=jx(S[n],1.0);tot+=len(j);open(OUT+'ui_'+n+'.jxl','wb').write(j);S[n].save('/tmp/ui_%s.png'%n);print(n,len(j))
    pix('ui',list(S.values()),[1]*len(S));print(list(S),tot)
