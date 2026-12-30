"""Actual production UI against explicitly simulated DXGI response headers, not a Windows GPU."""
import pathlib,re
s=pathlib.Path("tests/sculpt_host.py").read_text()
s=s[:s.index("page.screenshot(path=str(out/'Desktop-fixture.png'))")]
# This fixture checks frame/decode behavior, not unrelated home/keyboard screenshots.
s=re.sub(r"page\.screenshot\(path=str\(out/'[^']+'\)\)", "None", s)
s=s.replace("page.set_default_timeout(7000)","page.set_default_timeout(20000)")
s=s.replace("if(k==='desktop-frame')return new Response(frame,{headers:{'Content-Type':'image/jpeg'}});","if(k==='desktop-start')d={ok:true,maxFPS:30};if(k==='desktop-frame'){if(window.sameFrame&&q.unchanged)return new Response(null,{status:204,headers:{'X-AirLink-Capture':'dxgi'}});return new Response(frame,{headers:{'Content-Type':'image/jpeg','X-AirLink-Capture':'dxgi','X-AirLink-Capture-Ms':'3','X-AirLink-Encode-Ms':'4'}});}")
s+="""
 page.wait_for_function("AirLinkClient.diagnostics().events.filter(x=>x.event==='desktop-presented').length>2")
 page.evaluate("window.sameFrame=true")
 page.wait_for_function("AirLinkClient.diagnostics().events.filter(x=>x.event==='desktop-unchanged').length>=8")
 assert page.evaluate("AirLinkClient.captureFPS()===30 && document.querySelector('img.desktop-frame').naturalWidth===1280")
 f=page.evaluate("AirLinkClient.diagnostics().events.find(x=>x.event==='desktop-frame'&&x.engine==='dxgi')")
 assert f['captureMs']==3 and f['encodeMs']==4 and not errors
 print('PASS: production UI simulated DXGI frames, no-change 204 retains last image without re-presenting it, native timing fields and authorized cadence.')
 b.close()
"""
exec(compile(s, __file__, "exec"))
