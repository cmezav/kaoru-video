"""Build a Windows AMD64 COFF resource object from the original ICO (no SDK needed)."""
import struct as s
from pathlib import Path
root=Path(__file__).resolve().parents[1]
ico=(root/'assets/kaoru.ico').read_bytes()
count=s.unpack_from('<H',ico,4)[0]
items=[];group=s.pack('<HHH',0,1,count)
for i in range(count):
    w,h,c,r,planes,bits,size,offset=s.unpack_from('<BBBBHHII',ico,6+16*i)
    items.append((i+1,ico[offset:offset+size]))
    group+=s.pack('<BBBBHHIH',w,h,c,r,planes,bits,size,i+1)
tree={3:{i:{1033:b} for i,b in items},14:{1:{1033:group}}}
raw=bytearray(); rel=[]
def alloc(n):
    o=len(raw);raw.extend(b'\0'*n);return o
def align():
    while len(raw)%4:raw.append(0)
def directory(d):
    o=alloc(16+8*len(d));s.pack_into('<IIHHHH',raw,o,0,0,0,0,0,len(d))
    for n,(key,value) in enumerate(sorted(d.items())):
        if isinstance(value,dict): dest=directory(value)|0x80000000
        else:
            dest=alloc(16);align();data=alloc(len(value));raw[data:data+len(value)]=value;align()
            s.pack_into('<IIII',raw,dest,data,len(value),0,0);rel.append(dest)
        s.pack_into('<II',raw,o+16+8*n,key,dest)
    return o
directory(tree)
header=s.pack('<HHIIIHH',0x8664,1,0,60+len(raw)+10*len(rel),1,0,0)
section=s.pack('<8sIIIIIIHHI',b'.rsrc\0\0\0',0,0,len(raw),60,60+len(raw),0,len(rel),0,0x40300040)
relocs=b''.join(s.pack('<IIH',offset,0,3) for offset in rel)
symbol=s.pack('<8sIhHBB',b'.rsrc\0\0\0',0,1,0,3,0)
(root/'icon_windows_amd64.syso').write_bytes(header+section+raw+relocs+symbol+s.pack('<I',4))
