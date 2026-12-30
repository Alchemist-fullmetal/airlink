"""Offline replay: uses the real React app, never a real Windows endpoint."""
import argparse,json,math,time
from pathlib import Path
from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
ROOT=Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser();parser.add_argument('trace',type=Path);parser.add_argument('--report',type=Path);parser.add_argument('--validate-only',action='store_true');args=parser.parse_args()
if args.trace.stat().st_size>12_000_000:raise SystemExit('Trace too large')
d=json.loads(args.trace.read_text());events=d.get('events',[])
if d.get('format')!='airlink-replay' or d.get('schema')!=1 or not isinstance(events,list) or not 1<=len(events)<=20000:raise SystemExit('Invalid trace')
last=-1
for e in events:
 t=e.get('t');assert isinstance(t,(int,float)) and math.isfinite(t) and last<=t<=86_400_000,'Invalid time';last=t
 if e.get('event')=='pointer':
  assert e.get('type') in ['pointerdown','pointermove','pointerup','pointercancel','lostpointercapture']
  assert all(isinstance(e.get(k),(int,float)) and math.isfinite(e[k]) and abs(e[k])<=10000 for k in ['x','y','w','h','button']) and isinstance(e.get('id'),int) and -2147483648<=e['id']<=2147483647 and e['w']>0 and e['h']>0
if args.validate_only:
 print('Valid trace: %d events' % len(events));raise SystemExit(0)
w=ROOT/'web';html='<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><style>'+ (w/'style.css').read_text()+'</style><div id="root"></div>'
for f in ['sculpt/vendor/react.min.js','sculpt/vendor/react-dom.min.js']:html+='<script>'+ (w/f).read_text().replace('</script','<\\/script')+'</script>'
html+='''<script>window.WebSocket=class{constructor(){this.readyState=0;setTimeout(()=>this.onclose?.(),0)}close(){this.readyState=3}};window.calls=[];window.pb={available:false};window.mem=new Map();Object.defineProperty(window,'localStorage',{value:{getItem:k=>mem.get(k)||null,setItem:(k,v)=>mem.set(k,v)}});window.fetch=async function(url,options){const p=String(url),q=JSON.parse(options?.body||'{}');if(p.endsWith('input'))calls.push(q);return {ok:true,status:200,json:async()=>p.endsWith('endpoints')?{endpoints:[{url:'https://replay.invalid/',mode:'wifi-router'}],controls:true}:p.endsWith('baseline.json')?[]:p.endsWith('pair')?{session:'mock'}:p.endsWith('playback-status')?pb:p.endsWith('audio-status')?{available:true,volume:50,meter:true,peak:.2}: {ok:true,mode:'wifi-router'}}};</script>'''
s=(w/'app.js').read_text().replace("new URL('./', location.href).href","'https://replay.invalid/'").replace("ReactDOM.render(h(App), document.getElementById('root'));","window.air=ReactDOM.render(h(App), document.getElementById('root'));")
html+='<script>'+s.replace('</script','<\\/script')+'</script>'
viewport=d.get('meta',{}).get('viewport',{});width=max(280,min(1500,int(viewport.get('w',414))));height=max(300,min(1500,int(viewport.get('h',896))))
clicks=['left','right','double','double-right'];expected=[e['kind'] for e in events if e.get('event')=='command' and e.get('kind') in clicks and e.get('ok')];skipped=[];media_checks=[]
with sync_playwright() as p:
 b=launch_browser(p);page=b.new_page(viewport={'width':width,'height':height},has_touch=True,is_mobile=True);page.route('**/*',lambda route:route.abort());page.set_content(html);page.wait_for_function('air.state.status==="online"');page.evaluate('''()=>{air.session='mock';air.setState({authorized:true,page:'remote',remoteTab:'mouse',sounds:false});}''');page.wait_for_selector('.gesture-pad');base=events[0]['t'];prev=base
 for e in events:
  delay=min(550,max(0,e['t']-prev));prev=e['t'];
  if delay:page.wait_for_timeout(delay)
  typ=e.get('event')
  if typ=='pointer':
   if not page.locator('.gesture-pad').count():page.evaluate("air.selectRemote('mouse')");page.wait_for_selector('.gesture-pad')
   page.locator('.gesture-pad').evaluate('''(el,a)=>{el.style.setProperty('width',a.w+'px','important');el.style.setProperty('height',a.h+'px','important');el.style.setProperty('flex','none','important');el.style.boxSizing='border-box';const r=el.getBoundingClientRect();Object.defineProperty(performance,'now',{configurable:true,value:()=>a.t});try{el.dispatchEvent(new PointerEvent(a.type,{pointerId:a.id,pointerType:['touch','mouse','pen'].includes(a.pointer)?a.pointer:'touch',button:a.button,clientX:r.left+a.x,clientY:r.top+a.y,bubbles:true,cancelable:true}));}finally{delete performance.now;}}''',e)
  elif typ=='tab' and e.get('tab') in ['mouse','keyboard','media']:page.evaluate('(tab)=>air.selectRemote(tab)',e['tab'])
  elif typ=='button' and e.get('kind') in ['drag-start','drag-end']:
   skipped.append('Drag-button hold lifecycle not reproduced; separate regression tests cover it')
  elif typ=='button' and e.get('kind') in clicks:page.evaluate('(kind)=>air.explicitClick(kind)',e['kind'])
  elif typ=='playback':
   q={k:e[k] for k in ['available','playing','next','previous','seekable','position','duration','canPlay','canPause','toggle','status'] if k in e};q['id']='mock';page.evaluate('(q)=>{window.pb=q;air.setState({playback:q,playbackAt:Date.now()})}',q)
   if page.locator('.media-player').count():
    main=page.locator('.main-play');label=main.get_attribute('aria-label');wanted='Pause' if q.get('playing') else 'Play' if q.get('available') else 'Toggle playback (state unknown)';media_checks.append({'t':e['t'],'expected':wanted,'actual':label,'pass':label==wanted})
  elif typ=='media-intent':
   kind=e.get('kind');action=e.get('action');value=e.get('value');c=None
   if kind in ['key','media-action'] and action in ['play','pause','previous','next','mute','volumeup','volumedown']:c={'kind':kind,'key':action,'mediaId':'mock'}
   if kind in ['seek','volume','mute-set'] and isinstance(value,(int,float)) and math.isfinite(value):c={'kind':kind,'dy':value,'mediaId':'mock'}
   if c:page.evaluate('(c)=>{void air.mediaSend(c)}',c)
  elif typ=='connection' and e.get('status')=='offline':skipped.append('Offline transitions not reproduced')
  elif typ=='visibility' and e.get('hidden'):skipped.append('Browser visibility transitions not reproduced')
 page.wait_for_timeout(600);actual=page.evaluate('calls.map(c=>c.kind)');b.close()
report={'format':'airlink-replay-report','events':len(events),'truncated':bool(d.get('truncated')),'expected_clicks':expected,'replayed_clicks':[c for c in actual if c in clicks],'clicks_match':expected==[c for c in actual if c in clicks],'media_checks':media_checks,'skipped':sorted(set(skipped)),'limitations':'Mocked command success; pointer timestamps use the trace clock; idle gaps capped at 550ms; scheduling differs; real Windows, network faults, keyboard content and sound perception not replayed.'}
print(json.dumps(report,indent=2));
if args.report:args.report.write_text(json.dumps(report,indent=2))

if not report["clicks_match"] or not all(c["pass"] for c in media_checks): raise SystemExit(1)
