import hashlib,pathlib,struct
root=pathlib.Path(__file__).parent
p1=root/'setup/payload/RealVPNX.exe';p2=root/'dist/RealVPNX-1.6.4-rc.1-Setup.exe'

def check(p):
 b=p.read_bytes();off=struct.unpack_from('<I',b,0x3c)[0];assert b[off:off+4]==b'PE\0\0';assert struct.unpack_from('<H',b,off+4)[0]==0x8664
 nsects=struct.unpack_from('<H',b,off+6)[0];o=off+24;assert struct.unpack_from('<H',b,o)[0]==0x20b;assert struct.unpack_from('<H',b,o+68)[0]==2;assert struct.unpack_from('<II',b,o+112+4*8)==(0,0)
 sizeopt=struct.unpack_from('<H',b,off+20)[0];rsrc,rsrcsz=struct.unpack_from('<II',b,o+112+2*8)
 sections=[]
 for i in range(nsects):
  q=o+sizeopt+i*40;vs,va,rawsz,raw=struct.unpack_from('<IIII',b,q+8);sections.append((va,max(vs,rawsz),raw))
 def fileoff(rva):
  for va,sz,raw in sections:
   if va<=rva<va+sz:return raw+rva-va
  raise AssertionError('resource RVA not found')
 r=fileoff(rsrc)
 def child(rel,ident):
  n1,n2=struct.unpack_from('<HH',b,r+rel+12)
  for i in range(n1+n2):
   name,where=struct.unpack_from('<II',b,r+rel+16+8*i)
   if name==ident:return where
  raise AssertionError(f'missing resource {ident}')
 typ=child(0,16);assert typ>>31;idx=child(typ&0x7fffffff,1);assert idx>>31;lang=child(idx&0x7fffffff,1033);assert not(lang>>31)
 data,size=struct.unpack_from('<II',b,r+lang);v=b[fileoff(data):fileoff(data)+size];assert struct.unpack_from('<H',v)[0]==size
 assert 'VS_VERSION_INFO'.encode('utf-16le') in v
 assert 'ProductName'.encode('utf-16le') in v and 'RealVPNX Falcon'.encode('utf-16le') in v
 assert 'ProductVersion'.encode('utf-16le') in v and '1.6.4-rc.1'.encode('utf-16le') in v
 print(p.name,'PE x64 GUI unsigned; version resource and product name verified;',len(b),'bytes; SHA-256',hashlib.sha256(b).hexdigest());return b
b1=check(p1);b2=check(p2);assert b2.count(b1)==1
assert b'FALCON \xc2\xb7 1.6.4-rc.1' in b1
print('PASS: setup embeds exactly one byte-identical app with the current version.')
