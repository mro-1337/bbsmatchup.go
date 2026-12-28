# Composes and renders all music and effects to 16-bit PCM WAV (22050 Hz, mono).
# Every tune here was written for this game. Melodies are scale steps in eighth
# notes: '.' is a rest, '-' holds the note before it.
import numpy as np, wave, os
from scipy.signal import lfilter
R=22050; OUT='../assets/snd/'; os.makedirs(OUT,exist_ok=True); rng=np.random.default_rng(12)
hz=lambda n:440*2**((n-69)/12)
def env(n,a,d,s=0.0,r=.02):
    t=np.arange(n)/R; e=np.minimum(1,t/max(a,1e-4))*(s+(1-s)*np.exp(-t/d)); k=min(n,int(r*R)); e[-k:]*=np.linspace(1,0,k); return e
def tone(f,n,harm):
    t=np.arange(n)/R; return sum(a*np.sin(2*np.pi*f*h*t) for h,a in harm if f*h<R*.45)
SQ=[(h,1/h) for h in range(1,16,2)]; SAW=[(h,1/h) for h in range(1,14)]; TRI=[(1,1),(3,-1/9),(5,1/25)]
def lp(x,c):
    a=np.exp(-2*np.pi*c/R); return lfilter([1-a],[1,-a],x)
def lead(m,n): return .30*lp(tone(hz(m),n,SQ),3200)*env(n,.006,.35,.35,.03)
def soft(m,n): return .50*tone(hz(m),n,TRI)*env(n,.015,.5,.5,.05)
def bell(m,n):
    t=np.arange(n)/R;f=hz(m);return .42*np.sin(2*np.pi*f*t+1.6*np.exp(-t/.15)*np.sin(2*np.pi*f*3.01*t))*env(n,.002,.35,0,.05)
def pluck(m,n):
    p=int(R/hz(m));x=np.zeros(n);x[:p]=rng.uniform(-1,1,min(p,n));b=np.zeros(p+2);b[0]=1;b[p]=-.496;b[p+1]=-.496
    return .55*lfilter([1.0],b,x)*env(n,.001,.6,0,.05)
def brass(m,n): return .30*lp(tone(hz(m),n,SAW),1900)*env(n,.03,.5,.6,.05)
def bass(m,n): return .55*lp(tone(hz(m),n,SAW),700)*env(n,.005,.3,.4,.03)
def sub(m,n): return .60*tone(hz(m),n,TRI)*env(n,.008,.5,.5,.04)
def pad(m,n): return .11*lp(tone(hz(m),n,SAW)+tone(hz(m)*1.006,n,SAW),1100)*env(n,.18,9,.9,.25)
def kick(n=int(.22*R)):
    t=np.arange(n)/R;return .85*np.sin(2*np.pi*(48*t+9*(1-np.exp(-t/.03))))*np.exp(-t/.07)
def snare(n=int(.16*R)):
    t=np.arange(n)/R;w=rng.normal(0,1,n);return .22*(w-lp(w,900))*np.exp(-t/.05)+.2*np.sin(2*np.pi*185*t)*np.exp(-t/.04)
def hat(n=int(.05*R)):
    w=rng.normal(0,1,n);return .10*(w-lp(w,5000))*np.exp(-np.arange(n)/R/.014)
def wood(m,n=int(.09*R)): return .4*np.sin(2*np.pi*hz(m)*np.arange(n)/R)*np.exp(-np.arange(n)/R/.02)
MAJ=[0,2,4,5,7,9,11]; MIN=[0,2,3,5,7,8,10]; DOR=[0,2,3,5,7,9,10]; LYD=[0,2,4,6,7,9,11]; MIX=[0,2,4,5,7,9,10]
def song(name,bpm,root,scale,chords,mel,voice,bassv,bpat,drums,swing=0,arp=None,padon=True,octv=12,mv=1.0):
    st=60/bpm/2;bars=len(chords);n=int(round(bars*8*st*R));mix=np.zeros(n)
    def at(step): return int((step+(swing if step%2 else 0))*st*R)
    def put(x,step,g=1.0):          # tails wrap to the start, so the loop has no seam
        i=(at(step)+np.arange(len(x)))%n; np.add.at(mix,i,x*g)
    deg=lambda d:root+scale[d%7]+12*(d//7)
    s=''.join(mel.split('|')).split(); assert len(s)==bars*8,(name,len(s),bars*8)
    i=0
    while i<len(s):
        if s[i] in '.-': i+=1; continue
        j=i+1
        while j<len(s) and s[j]=='-': j+=1
        put(voice(deg(int(s[i]))+octv,int((j-i)*st*R*(1.0 if voice in(lead,brass,soft) else 1.6))),i,mv); i=j
    for b,c in enumerate(chords):
        if padon:
            for q in(0,2,4): put(pad(deg(c+q),int(8*st*R)),b*8)
        for k,p in enumerate(bpat.split()):
            if p!='.': put(bassv(deg(c+int(p))-12,int(st*R*1.3)),b*8+k)
        if arp:
            for k,p in enumerate(arp[1].split()):
                if p!='.': put(arp[0](deg(c+int(p))+12,int(st*R*1.8)),b*8+k,.42)
        for k in range(8):
            for fn,pat in drums:
                if pat[(b*8+k)%len(pat)]!='.': put(fn(),b*8+k)
    mix-=mix.mean(); mix=np.tanh(mix*1.1/np.percentile(abs(mix),99.5)*.75); save('mus_'+name,mix/abs(mix).max()*.70)
def save(n,x):
    w=wave.open(OUT+n+'.wav','wb');w.setparams((1,2,R,0,'NONE',''));w.writeframes((np.clip(x,-1,1)*32767).astype('<i2').tobytes());w.close()
K,S,H=kick,snare,hat
B=lambda m:(lambda:wood(m))
song('title',112,50,DOR,[0,3,0,6,2,3,4,4],'4 . 6 5 . 4 2 - | 3 . 5 7 - . 5 . | 4 . 6 5 . 8 7 - | 6 - 4 . 3 1 - . | 2 . 4 6 . 4 5 - | 7 . 5 3 . 5 6 - | 8 - 6 . 5 4 . 1 | 4 - - - . . . .',lead,bass,'0 . 0 7 . 0 4 .',[(K,'x...x...'),(S,'..x...x.'),(H,'xxxxxxxx')],arp=(pluck,'0 2 4 7 4 2 4 2'))
song('switchon',124,52,MIN,[0,0,5,5,3,3,6,4],'0 . . 4 . . 3 . | . 2 . 0 . . -1 . | 5 . . 4 . 2 . . | . 4 . 2 . 0 . . | 3 . 5 . . 7 . 5 | . 3 . . 2 . 3 . | 6 . . 5 . 3 . 1 | 4 . 3 . 1 . . .',bell,bass,'0 0 . 0 7 . 0 0',[(K,'x..x..x.'),(S,'....x...'),(H,'x.xxx.xx')],arp=(pluck,'0 4 7 4 9 7 4 7'))
song('bigorder',132,55,MAJ,[0,5,1,4,0,3,4,0],'2 4 . 5 4 . 7 . | 5 . 9 . 7 5 . . | 3 5 . 6 8 . 5 . | 6 . 4 . 1 . . . | 7 . 6 7 4 . 2 . | 5 3 . 5 8 . 7 . | 6 . 8 6 . 4 . 6 | 7 . . 4 0 . . .',bell,sub,'0 . 4 . 0 . 4 .',[(K,'x...x...'),(S,'..x...xx'),(H,'.x.x.x.x')],swing=.18,arp=(pluck,'. 2 . 4 . 2 . 4'),padon=False)
song('longhaul',92,48,MAJ,[0,2,5,3,0,4,3,3],'4 - - 2 . . 6 - | 6 - 4 . . . . . | 7 - - 9 . 7 5 - | 5 - - . 3 . . . | 2 - 4 - . 7 6 - | 8 - - 6 . 4 . . | 5 - 7 - 5 - 3 - | 3 - - - - . . .',soft,sub,'0 . . 4 . . 2 .',[(B(84),'x..x..x.'),(H,'..x...x.')],arp=(pluck,'0 . 2 4 . 2 . 4'))
song('countdown',148,45,MIN,[0,0,3,3,5,5,6,4],'0 . 0 2 . 0 4 . | 3 . 2 . 0 . -1 . | 3 . 3 5 . 3 7 . | 6 . 5 . 3 . 2 . | 5 . 7 5 . 9 7 . | . 5 . 7 . 5 4 . | 6 . 8 6 . 5 3 . | 4 5 6 8 . . . .',lead,bass,'0 0 7 0 0 7 0 7',[(K,'x.x.x.x.'),(S,'..x...x.'),(H,'xxxxxxxx')],octv=24,mv=.7,arp=(bell,'0 . 4 . 7 . 4 .'))
song('hightide',104,53,LYD,[0,1,0,1,5,4,1,1],'. . 4 - 6 - 3 - | 8 - - 5 - . . . | . . 9 - 7 - 6 - | 4 - - 3 - . 1 . | 5 - 7 - - 9 8 - | 6 - - 4 - . . . | 3 - 5 - 8 - 7 - | 5 - - - - - . .',bell,sub,'0 . . 0 . 4 . .',[(K,'x.......'),(H,'x..x..x.'),(B(76),'....x..x')],arp=(soft,'0 2 4 6 7 6 4 2'))
song('garden',118,57,MIX,[0,6,3,0,0,6,3,4],'4 5 4 2 . 0 2 . | 1 . 3 1 -1 . . . | 5 . 3 5 7 . 5 . | 4 - 2 . . . . . | 7 5 4 5 . 2 4 . | 6 . 5 3 1 . 3 . | 5 7 . 8 7 5 3 . | 4 . 1 . 0 . . .',pluck,sub,'0 . 4 . 7 . 4 .',[(K,'x...x...'),(B(79),'..x...x.'),(H,'.x.x.x.x')],arp=(pluck,'0 2 . 4 0 2 . 4'),padon=False,mv=1.2)
# Follow the Tune stays in D major with no melody, so the player's notes carry it
song('tune',108,50,MAJ,[0,5,3,4,0,5,3,0],'. '*63+'.',soft,bass,'0 . . 0 4 . 0 .',[(K,'x..x..x.'),(S,'....x...'),(H,'x.x.x.xx')],arp=(pluck,'0 . 4 . 2 . 4 .'))
song('sysop',126,46,DOR,[0,0,3,3,0,6,3,4],'0 . 2 4 . 4 . 3 | . 2 . 0 . . . . | 5 . 5 7 . 6 . 5 | . 3 . . 5 . . . | 7 . 4 . 2 4 . 7 | 8 . 6 . 3 . . . | 5 . 7 . 9 . 7 5 | 4 . 4 8 . . . .',brass,bass,'0 . 0 . 7 0 . 4',[(K,'x..xx...'),(S,'..x...x.'),(H,'xxxxxxxx')],swing=.1,octv=12)
song('marble',84,51,MAJ,[0,3,5,4,2,5,1,4],'. 4 . 6 - . 2 - | . 5 . 3 - . 0 - | 7 - . 5 . 9 - . | 8 - - 6 - . . . | . 6 . 4 - . 8 - | 7 - . 9 - . 4 - | 5 - 3 - . 1 - . | 4 - - - - - . .',bell,sub,'0 . . . 4 . . .',[(B(88),'x.....x.'),(H,'...x....')],arp=(soft,'0 4 2 7 4 2 4 7'))
# --- effects ---
def seq(ns,v=bell,step=.05,tail=.22):
    n=int((sum(step for _ in ns)+tail)*R)+1;x=np.zeros(n)
    for i,m in enumerate(ns):
        a=int(i*step*R);y=v(m,min(int((step+tail)*R),n-a));x[a:a+len(y)]+=y
    return x
def fx(n,x,pk=.75):save('fx_'+n,x/abs(x).max()*pk)
def sweep(f0,f1,s,noise=0):
    n=int(s*R);t=np.linspace(0,1,n);f=f0*(f1/f0)**t;y=np.sin(2*np.pi*np.cumsum(f)/R)
    if noise:y=y*(1-noise)+noise*lp(rng.normal(0,1,n),1600)*2
    return y*np.exp(-t*4)*np.minimum(1,np.arange(n)/60)
for i in range(6):fx('match%d'%(i+1),seq([74+2*i,79+2*i,83+2*i],step=.045),.55+.03*i)
for i,m in enumerate((62,66,69,71,74,78)):fx('tune%d'%i,bell(m+12,int(.55*R))+.6*soft(m,int(.55*R)))
fx('move',sweep(420,760,.09),.35);fx('bad',seq([52,47],lead,.09,.14),.45);fx('tick',wood(93),.4)
fx('power',seq([67,74,79,86],bell,.05,.3));fx('blast',sweep(260,42,.45,.55),.85);fx('weed',seq([64,59,69],pluck,.05,.2),.6)
fx('splash',lfilter([1,-.9],[1],rng.normal(0,1,int(.4*R)))*env(int(.4*R),.02,.09)*.5+sweep(900,260,.4)*.8,.6)
fx('cpu',seq([58,65],lead,.08,.12),.45);fx('win',seq([67,71,69,74,78,76,81,86],bell,.09,.5));fx('lose',seq([62,58,60,53],brass,.16,.4),.6)
fx('high',seq([74,78,81,79,83,86,90],bell,.085,.6))
