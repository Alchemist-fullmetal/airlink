"""Run from a source root (either version); same production client and authenticated mock JPEG workload."""
import sys,re,os
from pathlib import Path
sys.path.insert(0,str(Path('tests').resolve()))
s=Path('tests/frame_pacing_lab.py').read_text()
# Keep all original navigation assertions. Omit premeasurement screenshot I/O from both arms.
s=s.replace('exec(compile(code,__file__,\'exec\'))', '''code=re.sub(r"page\\.screenshot\\(path=str\\(out/'[^']+'\\)\\)", "None",code)
exec(compile(code,__file__,'exec'))''')
exec(compile(s,__file__,'exec'))
