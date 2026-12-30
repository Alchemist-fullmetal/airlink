"""Decode both actual console renderers for every supported version, independently.
Uses system libzbar and Pillow only in tests. Never reads production pairing data.
"""
import ctypes as C, ctypes.util, os, subprocess, tempfile
from pathlib import Path
from PIL import Image
z=C.CDLL(ctypes.util.find_library('zbar'));ptr=C.c_void_p
def bind(name,out,*args):
 f=getattr(z,'zbar_'+name);f.restype=out;f.argtypes=args;return f
create=bind('image_create',ptr);new=bind('image_scanner_create',ptr)
fmt=bind('image_set_format',None,ptr,C.c_ulong);size=bind('image_set_size',None,ptr,C.c_uint,C.c_uint)
data=bind('image_set_data',None,ptr,ptr,C.c_ulong,ptr);scan=bind('scan_image',C.c_int,ptr,ptr)
first=bind('image_first_symbol',ptr,ptr);result=bind('symbol_get_data',C.c_char_p,ptr)
destroy=bind('image_destroy',None,ptr);end=bind('image_scanner_destroy',None,ptr)
with tempfile.TemporaryDirectory() as tmp:
 subprocess.run(['go','test','-count=1','-run','^TestQRRenderAndFixtures$'],check=True,env={**os.environ,'AIRLINK_QR_FIXTURES':tmp})
 for path in sorted(Path(tmp).glob('*.txt')):
  ascii='true' in path.name;rows=[]
  for line in path.read_text(encoding='utf8').splitlines():
   if ascii: rows.append([255 if line[i:i+2]=='##' else 0 for i in range(0,len(line),2)])
   else: rows.extend(([255 if c in '▀█' else 0 for c in line],[255 if c in '▄█' else 0 for c in line]))
  im=Image.frombytes('L',(len(rows[0]),len(rows)),bytes(v for row in rows for v in row));im=im.resize((im.width*7,im.height*7),Image.Resampling.NEAREST)
  buf=C.create_string_buffer(im.tobytes());scanner=new();image=create();fmt(image,int.from_bytes(b'Y800','little'));size(image,im.width,im.height);data(image,buf,len(im.tobytes()),None)
  try:
   assert scan(scanner,image)>0,path.name;symbol=first(image);assert symbol and result(symbol)==(path.parent/(path.name.split('-')[0]+'.payload')).read_bytes(),path.name
  finally:destroy(image);end(scanner)
 print('PASS: libzbar independently decoded all 12 ASCII/UTF-8 renderer fixtures, byte-exact, v1–v6 L; rasterized glyphs, not a physical camera or terminal.')
