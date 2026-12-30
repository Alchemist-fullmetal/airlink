from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
from pathlib import Path
import math,sys
use_ws="--ws" in sys.argv
w=Path('web')
html='<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><style>'+ (w/'style.css').read_text()+'</style><div id="root"></div>'
mock='''<script>const mem=new Map();Object.defineProperty(window,'localStorage',{value:{getItem:k=>mem.get(k)||null,setItem:(k,v)=>mem.set(k,String(v)),removeItem:k=>mem.delete(k)}});window.calls=[];let level=0,vol=62,playing=true;window.noMedia=false;window.nextEnabled=false;window.mockInput=q=>{calls.push(q);if(q.kind==='volume')vol=q.dy;if(q.kind==='media-action'){if(q.key==='pause')playing=false;if(q.key==='play')playing=true}};window.fetch=async function(url,options){let p=String(url),q=JSON.parse(options?.body||'{}');if(p.endsWith('input')){window.mockInput(q)}return {ok:true,status:200,json:async()=>p.endsWith('endpoints')?{endpoints:[{url:'https://demo.invalid/',mode:'wifi-router'}],controls:true}:p.endsWith('baseline.json')?[]:p.endsWith('pair')?{session:'mock'}:p.endsWith('audio-status')?{available:true,volume:vol,muted:false,meter:true,peak:Math.abs(Math.sin(++level*.8))*.75}:p.endsWith('playback-status')?(window.noMedia?{available:false}:{available:true,title:'Demo track',artist:'Simulated Windows media',source:'Mock player',id:'mock-track',playing,seekable:true,next:window.nextEnabled,previous:true,canPlay:true,canPause:true,toggle:true,position:84,duration:242}):{ok:true,mode:'wifi-router',adapter:'Wi-Fi',serverIP:'127.0.0.1'}}};</script>'''

mock+="""<script>window.wsInstances=[];window.wsFrames=[];window.WebSocket=class{constructor(url){this.url=url;this.readyState=0;this.bufferedAmount=0;wsInstances.push(this);setTimeout(()=>{if(this.readyState===3)return;if(window.enableMockWS){this.readyState=1;this.onopen?.()}else{this.readyState=3;this.onclose?.()}},10)}send(raw){const q=JSON.parse(raw);if(q.session){setTimeout(()=>this.onmessage?.({data:JSON.stringify({type:'ready',seq:q.seq})}),5);return}wsFrames.push(q);mockInput(q);if(!window.dropAck)setTimeout(()=>{if(this.readyState===1)this.onmessage?.({data:JSON.stringify({type:'ack',seq:q.seq,status:200})})},10)}close(){this.readyState=3;setTimeout(()=>this.onclose?.(),0)}};window.enableMockWS="""+('true' if use_ws else 'false')+';</script>'

for f in ['sculpt/vendor/react.min.js','sculpt/vendor/react-dom.min.js']:
 html+='<script>'+ (w/f).read_text().replace('</script','<\\/script')+'</script>'
html+=mock+'<script>'+ (w/'app.js').read_text().replace("new URL('./', location.href).href","'https://demo.invalid/'").replace("ReactDOM.render(h(App), document.getElementById('root'));","window.air=ReactDOM.render(h(App), document.getElementById('root'));").replace('</script','<\\/script')+'</script>'
Path('previews').mkdir(exist_ok=True)
with sync_playwright() as p:
 b=launch_browser(p)
 page=b.new_page(viewport={'width':414,'height':896},device_scale_factor=1,is_mobile=True,has_touch=True)
 page.set_default_timeout(8000);errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
 def shot(path):
  if '--screenshots' in sys.argv:page.screenshot(path=path,full_page=True,animations='disabled')
 def idle():page.wait_for_function('!air.inputBusy&&!air.keyDraining&&!air.keyQueue.length&&!air.wsPending.size&&!air.tap')
 def count(n):
  try:page.wait_for_function('(n)=>calls.length>=n',arg=n);idle()
  except Exception:
   print("Gesture fixture context:",page.evaluate("()=>({authorized:air.state.authorized,status:air.state.status,more:air.state.more,events:air.diag.filter(x=>['gesture','button','command'].includes(x.event)).slice(-5),lastInput:calls.slice(-3).map(x=>x.kind),errors:0})"),errors,flush=True)
   raise
 page.set_content(html);page.get_by_text('Connected',exact=True).first.wait_for(timeout=5000)
 page.get_by_text('Connect to your PC',exact=True).wait_for();assert page.get_by_role('button',name='Pair to open Touchpad').is_disabled()
 shot('previews/AirLink-v056-login.png')
 page.get_by_placeholder('One-time code').fill('mock');page.get_by_role('button',name='Unlock controls').click();page.get_by_text('Your workspace',exact=True).wait_for()
 shot('previews/AirLink-v056-home.png')
 page.get_by_role('button',name='Open Keyboard').click();page.get_by_text('Keyboard studio',exact=True).wait_for();page.get_by_role('button',name='Full keys',exact=True).click();page.get_by_text('Full PC keyboard').wait_for()
 page.get_by_role('button',name='Workspace Home',exact=True).click();page.get_by_role('button',name='Open Touchpad').click();page.get_by_role('button',name='Left click',exact=True).wait_for();assert page.get_by_role('button',name='Left click',exact=True).is_enabled()
 if use_ws:
  page.get_by_text('WebSocket',exact=True).first.wait_for(timeout=14000)
 page.get_by_role('button',name='Remote settings').click();page.get_by_role('button',name='Start recording').click();page.get_by_role('button',name='Done').click();pad=page.get_by_role('group',name='Gesture touchpad');pad.scroll_into_view_if_needed();shot('previews/AirLink-v056-touchpad.png')
 box=pad.bounding_box();x=box['x']+box['width']*.25;y=box['y']+box['height']-30;right=box['x']+box['width']*.75
 def pointer(kind,id,px,py):
  pad.evaluate('(el, a)=>el.dispatchEvent(new PointerEvent(a.kind,{pointerId:a.id,pointerType:"touch",clientX:a.x,clientY:a.y,button:0,bubbles:true,cancelable:true}))',{'kind':kind,'id':id,'x':px,'y':py})
 def tap(px,py):
  # Send the two events on the same browser turn. Two external automation IPCs can exceed the production 300 ms tap cutoff under load.
  pad.evaluate("""(el,p)=>{ for(const type of ['pointerdown','pointerup'])el.dispatchEvent(new PointerEvent(type,{pointerId:1,pointerType:'touch',clientX:p[0],clientY:p[1],button:0,bubbles:true,cancelable:true})); }""",[px,py])
 def has(kind):return page.evaluate('(k)=>calls.some(c=>c.kind===k)',kind)
 def kinds_since(n):return page.evaluate('(n)=>calls.slice(n).map(c=>c.kind)',n)
 center=box['y']+box['height']*.35
 for px,py in [(x,center),(right,center),(x,y),(right,y)]:
  before=page.evaluate('calls.length');tap(px,py);count(before+1);assert kinds_since(before)==['left'],kinds_since(before)
 before=page.evaluate('calls.length');tap(x,center);tap(x,center);count(before+2);assert kinds_since(before)==['left','left']
 for label,kind in [('Left click','left'),('Right click','right')]:
  before=page.evaluate('calls.length');page.get_by_role('button',name=label,exact=True).click();count(before+1);assert kinds_since(before)==[kind]
 pad.scroll_into_view_if_needed();box=pad.bounding_box();x=box['x']+box['width']*.25;center=box['y']+box['height']*.35
 before=page.evaluate('calls.length');pointer('pointerdown',1,x,center);pointer('pointermove',1,x+30,center+20);pointer('pointerup',1,x+30,center+20);tap(x,center);page.wait_for_function('(n)=>calls.slice(n).some(c=>c.kind==="left")',arg=before);idle();seq=kinds_since(before);assert 'move' in seq and seq[-1]=='left' and [c for c in seq if c!='move']==['left'],seq
 before=page.evaluate('calls.length');pointer('pointerdown',1,x,center);pointer('pointerdown',2,x+45,center);pointer('pointermove',1,x,center+65);pointer('pointermove',2,x+45,center+65);pointer('pointerup',2,x+45,center+65);pointer('pointerup',1,x,center+65);count(before+1);seq=kinds_since(before);assert seq and all(c=='scroll' for c in seq),seq
 before=page.evaluate('calls.length');pointer('pointerdown',1,x,center);pointer('pointerdown',2,x+45,center);pointer('pointerup',2,x+45,center);pointer('pointerup',1,x,center);page.wait_for_timeout(330);assert kinds_since(before)==[]
 before=page.evaluate('calls.length');pointer('pointerdown',1,x,center);pointer('pointercancel',1,x,center);page.wait_for_timeout(330);assert kinds_since(before)==[]
 # Check viewport utilization and hold-to-drag event order.
 box=pad.bounding_box();assert box['height']>500,box
 left=page.get_by_role('button',name='Left click',exact=True);brect=left.bounding_box();before=page.evaluate('calls.length');page.mouse.move(brect['x']+35,brect['y']+20);page.mouse.down();page.wait_for_function('(n)=>calls.slice(n).some(c=>c.kind==="drag-start")',arg=before);idle();pointer('pointerdown',2,x,center);pointer('pointermove',2,x+60,center+30);pointer('pointerup',2,x+60,center+30);page.wait_for_function('(n)=>calls.slice(n).some(c=>c.kind==="drag-keep")',arg=before);page.mouse.up();page.wait_for_function('(n)=>calls.slice(n).some(c=>c.kind==="drag-end")',arg=before);idle();seq=kinds_since(before);assert seq[0]=='drag-start' and 'move' in seq and 'drag-keep' in seq and seq[-1]=='drag-end' and 'left' not in seq,seq
 page.set_viewport_size({'width':896,'height':414});page.wait_for_function('document.querySelector(".gesture-pad").getBoundingClientRect().width>600');box=pad.bounding_box();assert box['width']>600 and box['height']>235,box;shot('previews/AirLink-v056-landscape.png')
 page.set_viewport_size({'width':414,'height':896});page.get_by_role('button',name='Remote settings').click();shot('previews/AirLink-v056-settings.png');page.get_by_role('button',name='Done').click()
 page.get_by_role('button',name='Keyboard',exact=True).first.click();page.get_by_text('Keyboard studio',exact=True).wait_for();page.get_by_role('button',name='Shortcuts',exact=True).click();page.get_by_role('button',name='Copy',exact=True).click();idle();assert page.evaluate('calls.some(c=>c.key==="c"&&c.mods.includes("ctrl"))');page.get_by_role('button',name='Close app',exact=True).click();idle();assert page.evaluate('calls.some(c=>c.key==="f4"&&c.mods.includes("alt"))');page.get_by_role('button',name='+ Add shortcut',exact=True).click();page.get_by_label('Name',exact=True).fill('My shortcut');page.get_by_role('button',name='CTRL',exact=True).click();page.get_by_role('button',name='Save shortcut',exact=True).click();page.get_by_role('button',name='My shortcut',exact=True).click();idle();assert page.evaluate('JSON.parse(localStorage.getItem("airlink-shortcuts-v1")).length===1');shot('previews/AirLink-v064-shortcuts.png');page.get_by_role('button',name='Full keys',exact=True).click();page.get_by_text('Full PC keyboard').wait_for();page.get_by_role('button',name='CTRL',exact=True).click();page.get_by_role('button',name='a',exact=True).click();idle();assert page.evaluate('calls.some(c=>c.key==="a"&&c.mods.includes("ctrl"))');shot('previews/AirLink-v056-keyboard.png')
 page.get_by_role('button',name='Workspace Control',exact=True).click();page.get_by_role('button',name='Media',exact=True).click();page.get_by_text('Demo track').wait_for();shot('previews/AirLink-v056-media.png')
 page.get_by_role('button',name='Rewind 10 seconds').click();page.wait_for_function('calls.some(c=>c.kind==="seek")');idle();page.get_by_role('button',name='Pause').click();page.wait_for_function('calls.some(c=>c.kind==="media-action"&&c.key==="pause")');idle();page.get_by_role('button',name='Play',exact=True).wait_for();assert page.get_by_role('button',name='Next track').is_disabled();page.get_by_role('button',name='Play',exact=True).click();page.get_by_role('button',name='Pause',exact=True).wait_for()
 slider=page.get_by_role('slider',name='System volume');slider.focus();slider.press('ArrowRight');page.wait_for_function('calls.some(c=>c.kind==="volume")');idle();page.get_by_role('button',name='Mute',exact=True).click();page.wait_for_function('calls.some(c=>c.kind==="mute-set")');idle()
 page.get_by_role('button',name='Remote settings').click();page.get_by_role('button',name='Mark bug').click();page.get_by_role('button',name='Stop recording').click();page.get_by_role('button',name='Done').click();Path('previews/browser-recording.airtrace.json').write_text(page.evaluate('localStorage.getItem("airlink-diagnostics-056")'));assert page.evaluate('JSON.parse(localStorage.getItem("airlink-diagnostics-056")).events.some(e=>e.event==="gesture")');assert page.evaluate('JSON.parse(localStorage.getItem("airlink-diagnostics-056")).events.every(e=>!("text" in e)&&!("mediaId" in e))');
 if use_ws:
  assert page.evaluate('wsFrames.length>10'), 'WebSocket not exercised'
  # A sent but unacknowledged click must not be replayed over HTTP.
  page.get_by_role('button',name='Workspace Remote',exact=True).click();page.get_by_role('button',name='Right click',exact=True).wait_for();before=page.evaluate('calls.length');page.evaluate('window.dropAck=true');page.get_by_role('button',name='Right click',exact=True).click();page.wait_for_function('(n)=>calls.length===n+1',arg=before);page.evaluate('wsInstances.at(-1).close()');page.wait_for_function('!air.wsReady&&!air.inputBusy&&!air.keyDraining');assert kinds_since(before)==['right'],kinds_since(before);page.evaluate('window.dropAck=false');page.get_by_role('button',name='Right click',exact=True).click();count(before+2);assert kinds_since(before)==['right','right'],kinds_since(before);page.evaluate('air.wsRetry=0; air.connectSocket()');page.wait_for_function('air.wsReady');page.get_by_role('button',name='Workspace Control',exact=True).click();page.get_by_role('button',name='Media',exact=True).click();page.get_by_text('Demo track').wait_for()
 page.wait_for_function('!air.playbackBusy');page.evaluate('window.noMedia=true; air.pollPlayback()');page.get_by_role('button',name='Toggle playback (state unknown)').wait_for();assert page.get_by_role('button',name='Next track').is_disabled();page.get_by_role('button',name='Workspace Home',exact=True).click();page.get_by_role('button',name='Settings',exact=True).click();page.get_by_role('button',name='Range test',exact=True).click();page.get_by_role('button',name='Start range test').click();page.wait_for_function('air.live&&air.live.samples.length>=2');page.get_by_role('button',name='Stop & save walk').click();page.get_by_text('WALK COMPLETE',exact=True).wait_for();assert not errors,errors
 print(('WS + fallback' if use_ws else 'HTTP fallback')+' PASS: mocked browser surface single/double, dedicated left/right, move then tap, two-finger scroll/no click, cancel, keyboard modifiers, playback, seek, volume, mute, range start/stop; no page errors')
 b.close()
