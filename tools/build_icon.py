from PIL import Image,ImageDraw
from pathlib import Path
import io,struct
root=Path(__file__).resolve().parents[1]
im=Image.new('RGBA',(256,256));d=ImageDraw.Draw(im);s=256/48
pts=lambda a:[(round(x*s),round(y*s)) for x,y in a]
d.rounded_rectangle((5,5,251,251),radius=58,fill='#101e32',outline='#33748b',width=5)
d.polygon(pts([(7,32),(7,14),(12,14),(24,25),(36,14),(41,14),(41,32),(35,32),(35,23),(24,33),(13,23),(13,32)]),fill='#47d7ff')
d.line(pts([(20,39),(28,39)]),fill='#7ee7ff',width=8);d.line(pts([(23,36),(25,36)]),fill='#7ee7ff',width=7);d.ellipse((197,32,219,54),fill='#64eaff')
im.save(root/'branding/logo.png'); im.save(root/'branding/logo.ico',sizes=[(16,16),(32,32),(48,48),(256,256)])
# COFF resource for Go linker, each icon image plus group.
ico=(root/'branding/logo.ico').read_bytes();count=struct.unpack_from('<H',ico,4)[0];icons=[];groups=[]
for i in range(count):
 e=struct.unpack_from('<BBBBHHII',ico,6+i*16);icons.append(ico[e[7]:e[7]+e[6]]);groups.append(struct.pack('<BBBBHHIH',*e[:7],i+1))
group=struct.pack('<HHH',0,1,count)+b''.join(groups)
res=bytearray(); rel=[]
def alloc(n): o=len(res);res.extend(b'\0'*n);return o
def directory(n): o=alloc(16+8*n);struct.pack_into('<H',res,o+14,n);return o
def entry(o,i,k,v):struct.pack_into('<II',res,o+16+i*8,k,v)
base=directory(2); types=[(3,icons),(14,[group])];data=[]
for i,(typ,blobs) in enumerate(types):
 t=directory(len(blobs));entry(base,i,typ,t|0x80000000)
 for j,b in enumerate(blobs):
  sub=directory(1);entry(t,j,j+1,sub|0x80000000);desc=alloc(16);entry(sub,0,1033,desc);data.append((desc,b))
for desc,b in data:
 while len(res)%4:res.append(0)
 o=alloc(len(b));res[o:o+len(b)]=b;struct.pack_into('<IIII',res,desc,o,len(b),0,0);rel.append(struct.pack('<IIH',desc,0,3))
raw=60;rp=raw+len(res);sp=rp+len(rel)*10
hdr=struct.pack('<HHIIIHH',0x8664,1,0,sp,2,0,0)
sec=struct.pack('<8sIIIIIIHHI',b'.rsrc\0\0\0',0,0,len(res),raw,rp,0,len(rel),0,0x40300040)
sym=struct.pack('<8sIhHBB',b'.rsrc\0\0\0',0,1,0,3,1)
aux=struct.pack('<IHHIhBBH',len(res),len(rel),0,0,0,0,0,0)
(root/'windows/icon_windows_amd64.syso').write_bytes(hdr+sec+res+b''.join(rel)+sym+aux+struct.pack('<I',4))
