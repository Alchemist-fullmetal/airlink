"""Use production JS; ping stays online while authenticated keep stops working."""
import pathlib
s=pathlib.Path("tests/sculpt_host.py").read_text()
s=s[:s.index("page.screenshot(path=str(out/'Home.png'))")]
s=s.replace("let d={ok:true};","if(k==='keep'&&window.failHeartbeat)throw Error('fixture keep unavailable');let d={ok:true};")
s+="""
 page.evaluate("window.failHeartbeat=true")
 page.wait_for_function("AirLinkClient.diagnostics().events.some(e=>e.event==='heartbeat'&&!e.ok)",timeout=15000)
 assert not page.evaluate("AirBackend.snapshot().connected")
 before=page.evaluate("calls.filter(([k])=>k==='input').length")
 assert not page.evaluate("async()=> (await AirLinkClient.dispatch('left')).ok")
 assert page.evaluate("calls.filter(([k])=>k==='input').length") == before
 page.evaluate("window.failHeartbeat=false")
 page.wait_for_function("AirBackend.snapshot().connected && AirLinkClient.diagnostics().events.some(e=>e.event==='session-recovery'&&e.ok)",timeout=12000)
 assert page.evaluate("async()=> (await AirLinkClient.dispatch('left')).ok")
 print('PASS: healthy ping plus failed authorized heartbeat gates control; same-session authenticated keep explicitly restores it. Mock driver only.')
 b.close()
"""
exec(compile(s,__file__,"exec"))
