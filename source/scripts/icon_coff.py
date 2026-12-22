"""Generate amd64 Windows resource object from the supplied ICO; no extra linker needed."""
import struct as st
from pathlib import Path
import sys
ico=Path(sys.argv[1]).read_bytes()
reserved,kind,count=st.unpack_from('<HHH',ico)
assert (reserved,kind)==(0,1) and 1<=count<=32
images=[];group=bytearray(ico[:6])
for i in range(count):
    off=6+i*16
    width,height,colors,_,planes,depth,size,offset=st.unpack_from('<BBBBHHII',ico,off)
    assert 0<size<=len(ico)-offset
    images.append((i+1,ico[offset:offset+size]))
    group.extend(st.pack('<BBBBHHIH',width,height,colors,0,planes,depth,size,i+1))
buf=bytearray(); rel=[]
def put(d):
    pos=len(buf);buf.extend(d);return pos
def patch(index,i):st.pack_into('<I',buf,index,i)
def tree(d):
    pos=put(st.pack('<IIHHHH',0,0,0,0,0,len(d))+bytes(8*len(d)))
    for i,(ident,v) in enumerate(sorted(d.items())):
        at=pos+16+8*i
        patch(at,ident)
        if isinstance(v,dict):
            patch(at+4,0x80000000|tree(v))
        else:
            record=put(st.pack('<IIII',0,len(v),0,0))
            patch(at+4,record)
            rel.append((record,v))
    return pos
tree({3:{i:{1033:img} for i,img in images},14:{1:{1033:bytes(group)}}})
for record,value in rel:
    data=put(value+bytes((-len(value))%4))
    patch(record,data)
raw=bytes(buf); rawoff=60; reloff=rawoff+len(raw); symoff=reloff+10*len(rel)
name=b'.rsrc\0\0\0'
file=st.pack('<HHIIIHH',0x8664,1,0,symoff,1,0,0)
sect=st.pack('<8sIIIIIIHHI',name,0,0,len(raw),rawoff,reloff,0,len(rel),0,0x40300040)
relocations=b''.join(st.pack('<IIH',record,0,3) for record,_ in rel) # AMD64 ADDR32NB
symbol=st.pack('<8sIhHBB',name,0,1,0,3,0)
Path(sys.argv[2]).write_bytes(file+sect+raw+relocations+symbol+st.pack('<I',4))
