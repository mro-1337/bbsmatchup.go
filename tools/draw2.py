from art import *; from candy import CANDY; from font import FONT
from PIL import Image
import imagecodecs as ic, io, base64, random
W,H=640,384
CTL={'☻':2,'►':16,'◄':17,'▲':30,'▼':31}
EGA=[(0,0,0),(0,0,170),(0,170,0),(0,170,170),(170,0,0),(170,0,170),(170,85,0),(170,170,170),(85,85,85),(85,85,255),(85,255,85),(85,255,255),(255,85,85),(255,85,255),(255,255,85),(255,255,255)]
def toimg(s):
    a=np.frombuffer(s.get_data(),np.uint8).reshape(s.get_height(),s.get_stride()//4,4)
    return Image.fromarray(a[:,:,[2,1,0]].copy())
def text(im,x,y,s,col,scale=1,shadow=True):
    px=im.load();b=bytes(CTL[q] if q in CTL else q.encode('cp437')[0] for q in s)
    if isinstance(col,int):col=EGA[col]
    for dx,cc in(([(1,(0,0,0))] if shadow else [])+[(0,col)]):
        for i,ch in enumerate(b):
            for r in range(16):
                v=FONT[ch*16+r]
                for q in range(8):
                    if v&(128>>q):
                        for u in range(scale):
                            for w in range(scale):
                                X=x+(i*8+q)*scale+u+dx*scale;Y=y+r*scale+w+dx*scale
                                if 0<=X<im.width and 0<=Y<im.height:px[X,Y]=cc
def ctr(im,cx,y,s,col,scale=1):text(im,cx-len(s)*4*scale,y,s,col,scale)
GOLD=(255,214,110);PALE=(236,236,250);DIM=(150,150,200)
def logo(c,s,cx,y,size):
    c.select_font_face('DejaVu Serif',C.FONT_SLANT_NORMAL,C.FONT_WEIGHT_BOLD);c.set_font_size(size)
    e=c.text_extents(s);x=cx-e[2]/2-e[0]
    c.move_to(x,y);c.text_path(s);c.set_line_join(C.LINE_JOIN_ROUND)
    c.set_source_rgba(.01,.05,.07,1);c.set_line_width(size*.2);c.stroke_preserve()
    c.set_source_rgb(1,.80,.25);c.set_line_width(size*.09);c.stroke_preserve()
    c.set_source(lin(0,y-size*.75,0,y,[(0,(1,1,1)),(.45,(.50,.92,1)),(1,(.10,.42,.95))]));c.fill()
r=random.Random(21)
G=[]
for y in range(7):
    row=[]
    for x in range(8):
        while 1:
            k=r.randrange(6)
            if x>1 and row[-1]==row[-2]==k:continue
            if y>1 and G[y-1][x]==G[y-2][x]==k:continue
            break
        row.append(k)
    G.append(row)
G[3][2],G[3][3],G[3][4],G[2][5]=0,0,1,0; G[3][5]=0;G[2][4]=0;G[2][3]=2;G[2][5]=2  # swap (4,2)<->(4,3) makes 4
for a in (G,list(zip(*G))):
    for l in a:
        assert not any(l[i]==l[i+1]==l[i+2] for i in range(len(l)-2)),l
LIT={(x,y) for y in range(7) for x in range(8) if (x-3)**2+(y-4)**2*1.4<9 or (x,y) in((6,1),(7,1),(6,2),(0,0))}
SP={(1,5):6,(6,4):7}; FF={(6,1):True,(3,5):False}
BX,BY=8,32
def bar(im,x,y,w,f):
    for i in range(w):
        text(im,x+i*8,y,'█' if i<round(w*f) else '░',(150,225,80) if i<round(w*f) else (70,66,110),shadow=False)
def game(P=PIECES):
    s,c=surf(W,H);swamp(c,W,H);c.rectangle(0,0,W,H);c.set_source_rgba(.05,.03,.12,.62);c.fill()
    c.rectangle(BX-4,BY-4,392,344);c.set_source_rgb(.35,.62,.95);c.fill()
    for y in range(7):
        for x in range(8):
            X,Y=BX+x*48,BY+y*48;tile(c,X,Y,(x,y) in LIT,(x+y)%2)
            spr(c,P[SP.get((x,y),G[y][x])],X,Y)
            if (x,y) in FF:
                c.save();c.translate(X,Y);firefly(c,FF[(x,y)]);c.restore()
    for (x,y),col in(((4,3),(1,1,1)),((4,2),(1,.85,.3))):
        c.rectangle(BX+x*48+1.5,BY+y*48+1.5,45,45);c.set_line_width(3);c.set_source_rgb(*col);c.stroke()
    panel(c,408,28,224,344)
    spr(c,P[6],420,238,.62);spr(c,P[7],420,270,.62)
    c.save();c.translate(420,206);c.scale(.62,.62);firefly(c);c.restore()
    im=toimg(s)
    text(im,8,6,'BBS MATCH UP',GOLD);text(im,120,6,'Level 12: Busy Signal',PALE)
    text(im,424,38,'SCORE',DIM);text(im,520,38,' 18,450',GOLD)
    text(im,424,58,'BEST',DIM);text(im,520,58,' 24,900',PALE)
    text(im,424,84,'MOVES LEFT',DIM);text(im,560,78,'14',GOLD,2)
    text(im,424,116,'SECTORS ON',DIM);text(im,536,116,f'{len(LIT)} of 56',PALE);bar(im,424,134,24,len(LIT)/56)
    text(im,424,160,'POWER PIECES',GOLD);text(im,424,178,'Made by bigger matches',DIM)
    for y,a in ((212,'SugarRush row/column'),(244,'Cupcake   one kind'),(276,'Popcorn   3x3 burst')) if P is CANDY else ((212,'LineNoise row/column'),(244,'Sysop     one kind'),(276,'Zip Bomb  3x3 burst')):text(im,456,y,a,PALE)
    for y,k,a in((308,'Arrows',' move  '),(328,'H',' hint '),(348,'M',' sound:on')):
        text(im,424,y,k,GOLD);text(im,424+8*len(k),y,a,PALE)
    text(im,544,308,'Spc',GOLD);text(im,568,308,' swap',PALE)
    text(im,544,348,'I',GOLD);text(im,552,348,' icons',PALE)
    text(im,544,328,'Q',GOLD);text(im,552,328,' quit',PALE)
    return im
def title():
    s,c=surf(W,H);swamp(c,W,H)
    logo(c,'BBS Match Up',320,94,66)
    for i,x in enumerate((92,170,248,326,404,482)):spr(c,PIECES[i],x,256,1.35)
    panel(c,152,134,336,96)
    im=toimg(s)
    ctr(im,320,144,'Match three. Bring the board online.',PALE)
    for x,y,k,a in((184,172,'P','lay level 12'),(184,196,'L','evel list'),(336,172,'H','igh scores'),(336,196,'R','ules')):
        text(im,x,y,'['+k+']',GOLD);text(im,x+24,y,a,PALE)
    ctr(im,320,356,'Welcome back, NIGHT OWL   Node 2   47 min left',PALE);return im
def scores():
    s,c=surf(W,H);swamp(c,W,H);c.rectangle(0,0,W,H);c.set_source_rgba(.05,.03,.12,.45);c.fill()
    logo(c,'Connected!',160,62,42);panel(c,16,84,288,284);panel(c,320,16,304,352)
    for i,x in enumerate((60,124,188)):
        if i==2:c.push_group()
        spr(c,PIECES[6],x,102,1.4)
        if i==2:c.pop_group_to_source();c.paint_with_alpha(.22)
    im=toimg(s);text(im,36,186,'Level 12: Busy Signal',PALE)
    for i,(a,b) in enumerate((('Matches','15,300'),('Cascades x5','6,400'),('9 moves left','2,250'))):
        text(im,36,214+i*20,a,DIM);text(im,284-8*len(b),214+i*20,b,PALE)
    text(im,36,280,'TOTAL',GOLD);text(im,284-96,272,'23,950',GOLD,2)
    text(im,36,316,'New rank on this board: 3rd',(150,225,80));text(im,36,340,'[N]ext  [R]etry  [L]ist',GOLD)
    ctr(im,472,28,'TOP TEN CALLERS',GOLD)
    for i,(n,l,p) in enumerate((('PHONE PHREAK',31,'412,700'),('MODEM MAGGIE',27,'358,150'),('NIGHT OWL',12,'201,350'),('BAUD TO DEATH',14,'188,900'),('CARRIER LOST',13,'164,250'),('ZMODEM ZED',11,'140,600'),('SYSOP',9,'121,000'),('ANSI ANNIE',8,'98,450'),('HAYES CODE',6,'70,300'),('LURKER 404',3,'31,850'))):
        n=n.replace('PHONE PHREAK','PHONE PHREAK');col=(150,225,80) if n=='NIGHT OWL' else PALE;y=58+i*27
        text(im,336,y,f'{i+1:2}  {n:<16}L{l:<3}',col);text(im,608-8*len(p),y,p,col)
    text(im,336,342,'Scores shared by all nodes',DIM);return im
def ansi():
    im=Image.new('RGB',(W,H));px=im.load()
    def put(cx,cy,s,fg,bg=0):
        im.paste(EGA[bg],(cx*8,cy*16,(cx+len(s))*8,cy*16+16));text(im,cx*8,cy*16,s,EGA[fg],shadow=False)
    A=[([' ▄▀▀▄ ',' █  █ ',' ▀  ▀ '],12),(['-▐██▌-','-▐██▌-','-▐██▌-'],10),([' █▀█▄ ',' █▄██ ',' █░░█ '],9),(['   ▄█ ',' ▄██▀ ','  █▀  '],14),(['  ▄▄  ','  ▀▀  ',' ▄██▄ '],13),(['▄▄▄▄  ','████▀█','▀██▀▀ '],6),(['▄ ▄▄ ▄','██████','▀▀▀▀▀▀'],11),(['▄▄▄  *','██▐▌██','██▐▌██'],15)]
    put(1,0,'BBS MATCH UP',14);put(15,0,'Level 12: Busy Signal',7)
    for y in range(7):
        for x in range(8):
            g,f=A[SP.get((x,y),G[y][x])];bg=3 if (x,y) in LIT else 0
            if bg==3:bg=1 if f!=9 else 3
            for q in range(3):put(1+x*6,2+y*3+q,g[q],f,bg)
            if (x,y) in FF: 
                put(1+x*6,3+y*3,'◄' if FF[(x,y)] else '▲',15,bg);put(6+x*6,3+y*3,'►' if FF[(x,y)] else '▼',15,bg)
            if (x,y) in((4,3),(4,2)):
                f=15 if y==3 else 14
                for q,(a,b) in enumerate((('┌','┐'),('│','│'),('└','┘'))):put(1+x*6,2+y*3+q,a,f,bg);put(6+x*6,2+y*3+q,b,f,bg)
    X=51;put(X,2,'╔'+'═'*26+'╗',6)
    for y in range(3,22):put(X,y,'║',6);put(X+27,y,'║',6)
    put(X,22,'╚'+'═'*26+'╝',6)
    for y,a,b,f in((3,'Score','18,450',14),(4,'Best','24,900',7),(6,'Moves left','14',14),(8,'Sectors on',f'{len(LIT)} of 56',7)):
        put(X+2,y,a,8);put(X+26-len(b),y,b,f)
    n=round(24*len(LIT)/56);put(X+2,9,'█'*n,10);put(X+2+n,9,'░'*(24-n),8)
    put(X+2,11,'POWER PIECES',14)
    for y,a in((12,'◄► LineNoise row/column'),(13,' ☻ Sysop     one kind'),(14,' ▒ Zip Bomb  3x3 burst')):put(X+2,y,a,7)
    for y,k,a in((16,'Arrows',' move the cursor'),(17,'Space',' pick, then swap'),(18,'H',' hint'),(19,'M',' sound: on'),(20,'I',' icons'),(21,'Q',' quit')):put(X+2,y,k,14);put(X+2+len(k),y,a,7)
    return im
def master(n):
    s,c=surf(48*8,48*5)
    for l in(0,1,2):
        for i,f in enumerate(PIECES):
            if l<2:tile(c,i*48,l*48,l,0)
            c.save();c.translate(i*48,l*48);f(c);c.restore()
        if l<2:
            for i,f in enumerate(CANDY):tile(c,i*48,144+l*48,l,0);spr(c,f,i*48,144+l*48)
    im=toimg(s);px=im.load()
    ui=[GOLD,PALE,DIM,(150,225,80),(255,255,255),(255,217,77),(18,11,38),(115,204,255),(51,77,158),(89,158,242)]
    # give flat UI colours enough weight to survive quantising
    for i,u in enumerate(ui):im.paste(u,(i*38,96,i*38+38,110))
    return im.quantize(n,method=Image.Quantize.FASTOCTREE if 0 else Image.Quantize.MAXCOVERAGE,kmeans=4)
def sixel(im,colors=128):
    p=im.quantize(palette=master(colors),dither=0);pal=p.getpalette()[:colors*3];a=np.array(p)
    # sixel palette is 0..100 per channel
    pal100=[round(v*100/255) for v in pal];o=[b'\x1bPq"1;1;%d;%d'%(im.width,im.height)]
    for i in range(len(pal)//3):o.append(b'#%d;2;%d;%d;%d'%(i,*pal100[i*3:i*3+3]))
    for y in range(0,im.height,6):
        b=a[y:y+6]
        for k in np.unique(b):
            v=((b==k)*(1<<np.arange(b.shape[0]))[:,None]).sum(0)+63;o.append(b'#%d'%k);i=0
            while i<len(v):
                j=i
                while j<len(v) and v[j]==v[i]:j+=1
                n=j-i;o.append((b'!%d'%n if n>3 else b'')+bytes([v[i]])*(1 if n>3 else n));i=j
            o.append(b'$')
        o.append(b'-')
    o.append(b'\x1b\\');lut=np.array([round(v*255/100) for v in pal100],np.uint8).reshape(-1,3)
    return Image.fromarray(lut[a]),len(b''.join(o))
def jxl(im):
    d=ic.jpegxl_encode(np.array(im),distance=0.4,effort=7);return Image.fromarray(ic.jpegxl_decode(d)),len(d)
def save(im,n):im.resize((W*2,H*2),Image.NEAREST).save(n)
def picker():
    s,c=surf(W,H);swamp(c,W,H);c.rectangle(0,0,W,H);c.set_source_rgba(.05,.03,.12,.35);c.fill()
    logo(c,'Choose your icons',320,50,38)
    for i,P in enumerate((PIECES,CANDY)):
        y=72+i*136;panel(c,24,y,592,126)
        if i==1:
            c.rectangle(23,y-1,594,128);c.set_line_width(4);c.set_source_rgb(1,.85,.3);c.stroke()
        for k in range(6):
            x=48+k*56;tile(c,x,y+54,i==1,0);spr(c,P[k],x,y+54)
        for k,q in enumerate((None,6,7)):
            x=432+k*56;tile(c,x,y+54,i==1,0)
            if q:spr(c,P[q],x,y+54)
            else:
                c.save();c.translate(x,y+54);firefly(c);c.restore()
    im=toimg(s)
    for i,(n,d) in enumerate((('TECH','BBS hardware'),('CANDY','Sweet shop'))):
        y=72+i*136;text(im,48,y+12,str(i+1)+' '+n,GOLD);text(im,48,y+32,d,DIM);text(im,432,y+32,'Power pieces',DIM)
        if i==1:text(im,216,y+12,'In use now',(150,225,80))
    text(im,56,350,'1-2',GOLD);text(im,80,350,' or arrows',PALE);text(im,216,350,'Enter',GOLD);text(im,256,350,' use this set',PALE);text(im,408,350,'Esc',GOLD);text(im,432,350,' back to game',PALE)
    return im
