"""Package an explicitly staged AirLink distribution. No network, publish or upload steps."""
import argparse, hashlib, io, sys, zipfile
from pathlib import Path
ap=argparse.ArgumentParser();ap.add_argument("stage",type=Path);ap.add_argument("output",type=Path);args=ap.parse_args()
stage=args.stage.resolve();out=args.output.resolve()
if stage==out or stage in out.parents or out.exists():raise SystemExit("Output must be a new ZIP outside the staging directory")
required={"AirLink.exe","AirLink-arm64.exe","START-AIRLINK.cmd","START-NATIVE-EXPERIMENTAL.cmd","README-FIRST.md","BENCHMARKS.md","VERIFICATION.md","REPRODUCE.md","THIRD-PARTY-NOTICES.md"}
allowdirs={'evidence','source','tools','notices'}
for name in required:
 if not (stage/name).is_file(): raise SystemExit("Missing "+name)
entries={}
for p in sorted(stage.rglob('*')):
 r=p.relative_to(stage)
 if p.is_symlink(): raise SystemExit("Refuse symlink: "+str(r))
 if not p.is_file() or '__pycache__' in r.parts or '.git' in r.parts or r.suffix in ('.pyc','.pyo'):continue
 if r.parts[:2] in [('source','previews'),('source','verification')]:continue
 if len(r.parts)==1 and p.name not in required:continue
 if len(r.parts)>1 and r.parts[0] not in allowdirs:raise SystemExit("Unexpected top-level folder "+r.parts[0])
 if len(r.parts)>1 and p.suffix.lower() in {'.exe','.pem','.key','.pfx','.cer','.zip','.prof'}:raise SystemExit("Unexpected embedded artifact "+str(r))
 entries[r.as_posix()]=p
for arc in ('AirLink.exe','AirLink-arm64.exe'):
 b=entries[arc].read_bytes(); pe=int.from_bytes(b[60:64],'little')
 machine=int.from_bytes(b[pe+4:pe+6],'little')
 assert b[:2]==b'MZ' and b[pe:pe+4]==b'PE\0\0' and machine==({'AirLink.exe':0x8664,'AirLink-arm64.exe':0xaa64}[arc])
hashes={k:hashlib.sha256(p.read_bytes()).hexdigest() for k,p in entries.items()}
manifest=''.join(f'{h}  {k}\n' for k,h in sorted(hashes.items())).encode()
with zipfile.ZipFile(out,'x',compression=zipfile.ZIP_DEFLATED,compresslevel=6) as z:
 for k in sorted(list(entries)+['SHA256SUMS.txt']):
  info=zipfile.ZipInfo(k,(2026,1,1,0,0,0));info.compress_type=zipfile.ZIP_DEFLATED;info.external_attr=0o100644<<16
  z.writestr(info,manifest if k=='SHA256SUMS.txt' else entries[k].read_bytes(),compresslevel=6)
with zipfile.ZipFile(out) as z:
 assert z.testzip() is None and len(set(z.namelist()))==len(entries)+1
 assert all(hashlib.sha256(z.read(k)).hexdigest()==h for k,h in hashes.items())
print('ZIP',out.name,out.stat().st_size,'bytes',len(entries)+1,'entries',hashlib.sha256(out.read_bytes()).hexdigest())
