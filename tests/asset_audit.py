"""Offline release check. Validate every distributed audio sample against curated source PCM."""
from pathlib import Path
import json,wave,base64,re,hashlib
root=Path('SCULPT-AUDIO')
expect={'kenTap':'kenney_ui-audio.zip/Audio/click1.ogg','kenSwitch':'kenney_interface-sounds.zip/Audio/switch_001.ogg'}
manifest=json.loads((root/'manifest.json').read_text())
assert {m['name']:m['source'] for m in manifest}==expect
assert {p.stem for p in root.glob('*.wav')}==set(expect)
js=Path('web/sculpt/sound-bank.js').read_text()
bank=json.loads(js.split('window.AirSoundBank=',1)[1].rstrip(';\n'))
assert set(bank)==set(expect)
for n in expect:
 with wave.open(str(root/(n+'.wav'))) as r:
  assert (r.getnchannels(),r.getsampwidth(),r.getframerate())==(1,2,32000)
  data=r.readframes(r.getnframes());assert base64.b64decode(bank[n],validate=True)==data
 print(n,expect[n],len(data),'PCM bytes',hashlib.sha256(data).hexdigest())
for p in root.glob('*LICENSE.txt'):assert 'CC0' in p.read_text()
assert not Path('web/react.js').exists() and not Path('web/react-dom.js').exists()
print('PASS: two CC0 clip sources match embedded bytes; no unlisted WAV; React vendor is canonical.')
