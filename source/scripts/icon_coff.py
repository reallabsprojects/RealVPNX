"""Generate amd64 Windows resource object from the supplied ICO; no extra linker needed."""
import struct as st
from pathlib import Path
import sys
ico=Path(sys.argv[1]).read_bytes()
version='1.6.4-rc.1'
filename=sys.argv[3] if len(sys.argv)>3 else 'RealVPNX.exe'

def aligned(b):
    return b+bytes((-len(b))%4)
def wstr(s):
    return (s+'\0').encode('utf-16le')
def vsblock(key, value=b'', kind=0, value_len=None, children=()):
    b=aligned(bytes(6)+wstr(key))+value
    if children:
        b=aligned(b)
        for i,c in enumerate(children):
            b+=c
            if i+1<len(children): b=aligned(b)
    if value_len is None: value_len=len(value)//2 if kind==1 else len(value)
    return st.pack('<HHH',len(b),value_len,kind)+b[6:]
def sfield(k,v): return vsblock(k,wstr(v),kind=1)
fixed=st.pack('<13I',0xFEEF04BD,0x00010000,(1<<16)|6,(4<<16)|1,(1<<16)|6,(4<<16)|1,0x3f,2,0x40004,1,0,0,0)
strings=vsblock('040904b0',kind=1,children=tuple(sfield(k,v) for k,v in [
    ('CompanyName','Real Labs'),('FileDescription','RealVPNX Falcon Setup' if 'Setup' in filename else 'RealVPNX Falcon'),
    ('FileVersion',version),('InternalName',filename),('LegalCopyright','Copyright 2026 Amir Mirbagheri / Real Labs'),
    ('OriginalFilename',filename),('ProductName','RealVPNX Falcon'),('ProductVersion',version)]))
sfi=vsblock('StringFileInfo',kind=1,children=(strings,))
translation=vsblock('Translation',st.pack('<HH',0x409,1200))
vfi=vsblock('VarFileInfo',kind=1,children=(translation,))
version_data=vsblock('VS_VERSION_INFO',fixed,children=(sfi,vfi))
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
tree({3:{i:{1033:img} for i,img in images},14:{1:{1033:bytes(group)}},16:{1:{1033:version_data}}})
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
