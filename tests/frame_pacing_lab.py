"""Same headless Chromium / synthetic Windows JPEG and synthetic service delay; no real GPU/capture/transport."""
import json,os,re,statistics,sys
from pathlib import Path
from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
source=Path('tests/sculpt_host.py').read_text()
# Reuse the unmodified fixture until immediately after the desktop becomes active.
code=source[:source.index("page.screenshot(path=str(out/'Desktop-fixture.png'))")]
code=code.replace("if(k==='desktop-frame')return new Response(frame,{headers:{'Content-Type':'image/jpeg'}});","if(k==='desktop-frame'){await new Promise(r=>setTimeout(r,45));return new Response(frame,{headers:{'Content-Type':'image/jpeg'}});}")
code+= """
 page.wait_for_timeout(300);start=page.evaluate('performance.now()');page.wait_for_timeout(4000);end=page.evaluate('performance.now()');start_t=end-start
 frames=page.evaluate('AirLinkClient.diagnostics().events.filter(x=>x.event==="desktop-presented").map(x=>x.t)')
 vals=[b-a for a,b in zip(frames,frames[1:]) if a>=frames[-1]-start_t]
 med=statistics.median(vals);print(json.dumps({'workload':'1280x720 fixed synthetic JPEG, artificial 45 ms service delay','sample_intervals':len(vals),'fps_from_median_present_interval':round(1000/med,2),'median_present_ms':med,'p95_present_ms':sorted(vals)[int(.95*(len(vals)-1))],'window_ms':round(start_t)}))
 b.close()
"""
exec(compile(code,__file__,'exec'))
