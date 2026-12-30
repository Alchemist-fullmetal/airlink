"""Production entry point/assets, fixture HTTPS host protocol & synthesized motion.
No physical device or user account is accessed. Uses Playwright host interception.
"""
from pathlib import Path
import json,mimetypes
from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
web=Path('web');origin='https://fixture.invalid';base='/airlink-fixture/'
with sync_playwright() as p:
 b=launch_browser(p)
 for grant_context in [True,False]:
  page=b.new_page(viewport={'width':414,'height':896},is_mobile=True,has_touch=True)
  calls=[];errors=[];urls=[];category=['editor'];page.on('pageerror',lambda e:errors.append(str(e)))
  def route(r):
   url=r.request.url;urls.append(url);k=url.split(base)[-1].split('?')[0];q=r.request.post_data_json if r.request.method=='POST' else None
   if r.request.method=='POST':calls.append((k,q))
   payload={'ok':True}
   if k=='ping':payload.update(mode='wifi-router',adapter='test',serverIP='127.0.0.1')
   elif k=='endpoints':payload={'endpoints':[{'url':origin+base,'mode':'wifi-router'}],'controls':True}
   elif k=='pair':payload={'session':'test-session','permissions':{'mouse':True,'keyboard':True,'media':True,'context':grant_context}}
   elif k=='context-status':payload={'category':category[0]}
   elif r.request.method=='GET' and (web/(k or 'index.html')).is_file():return r.fulfill(path=str(web/(k or 'index.html')),content_type=mimetypes.guess_type(k or 'index.html')[0] or 'application/octet-stream')
   r.fulfill(json=payload)
  page.route(origin+'/**',route)
  page.add_init_script("""window.askCount=0;window.grant='denied';window.DeviceMotionEvent=class{static requestPermission(){window.askCount++;return Promise.resolve(window.grant)}};
window.WebSocket=class{constructor(){this.readyState=0;setTimeout(()=>{this.readyState=3;this.onclose?.()},10)}close(){this.readyState=3}};
window.fireMotion=()=>{const e=new Event('devicemotion');Object.defineProperty(e,'rotationRate',{value:{alpha:90,beta:20,gamma:0}});window.dispatchEvent(e)};
""")
  page.goto(origin+base+'?v=1#code=DeAdBeEf')
  field=page.get_by_placeholder('One-time code');field.wait_for();assert field.input_value()=='deadbeef'
  assert page.url==origin+base+'?v=1' and not any(k=='pair' for k,_ in calls)
  page.get_by_role('button',name='Pair securely').click();page.wait_for_function('AirBackend.snapshot().connected')
  assert [v for k,v in calls if k=='pair']==[{'code':'deadbeef'}]
  assert not any('deadbeef' in url.lower() or '#code=' in url for url in urls)
  page.locator('.tab[data-action="nav.remote"]').click()
  if not grant_context:
   page.wait_for_timeout(2000);assert not any(k=='context-status' for k,_ in calls);assert not page.locator('.smart-card').count();page.close();continue
  deck=page.locator('.smart-card');deck.get_by_role('button',name='Save',exact=True).wait_for()
  deck.get_by_role('button',name='Save',exact=True).click();page.wait_for_function('true');page.wait_for_timeout(160)
  assert any(k=='input' and q.get('key')=='s' and q.get('mods')==['ctrl'] for k,q in calls)
  # Host category changes while a finger rests on an existing action.
  key=deck.get_by_role('button',name='Save',exact=True);key.scroll_into_view_if_needed();kb=key.bounding_box();page.mouse.move(kb['x']+kb['width']/2,kb['y']+kb['height']/2);page.mouse.down();category[0]='terminal';page.wait_for_timeout(2100);assert key.is_visible();page.mouse.up();deck.get_by_role('button',name='Interrupt').wait_for()
  category[0]='editor';deck.get_by_role('button',name='Save',exact=True).wait_for()
  deck.get_by_role('button',name='Pin deck').click();category[0]='presentation';page.wait_for_timeout(2050);assert deck.get_by_role('button',name='Save',exact=True).is_visible()
  deck.get_by_role('button',name='Unpin deck').click();deck.get_by_role('button',name='Start show').wait_for()
  enable=page.locator('[data-action="gyro.enable"]');enable.click();page.get_by_text('Motion permission denied.',exact=False).wait_for()
  assert page.evaluate('askCount')==1;page.evaluate("window.grant='granted'");enable.click();aim=page.locator('[data-action="gyro.aim"]');aim.wait_for()
  count=lambda:sum(1 for k,q in calls if k=='input' and q.get('kind')=='move')
  page.evaluate('AirLinkClient.toggleRecording()');page.evaluate('fireMotion()');page.wait_for_timeout(90);assert count()==0
  aim.scroll_into_view_if_needed();box=aim.bounding_box();page.mouse.move(box['x']+box['width']/2,box['y']+box['height']/2);page.mouse.down();assert page.get_by_text('Aiming. Release to stop.',exact=True).count(),page.evaluate("()=>[document.elementFromPoint("+str(box['x']+box['width']/2)+","+str(box['y']+box['height']/2)+")?.outerHTML?.slice(0,150),document.querySelector('[data-action=\"gyro.aim\"]')?.parentElement?.parentElement?.innerText]")
  page.evaluate('window.motionTimer=setInterval(fireMotion,12)');page.wait_for_timeout(330);page.mouse.up();page.wait_for_timeout(120);n=count();assert n>0,(errors,calls[-16:],page.locator('[data-action=\"gyro.aim\"]').count())
  page.wait_for_timeout(250);assert count()==n;page.evaluate('clearInterval(window.motionTimer)')
  # Exercise both browser cancellation paths during live synthetic rotation.
  for end in ('pointercancel','lostpointercapture'):
   box=aim.bounding_box();page.mouse.move(box['x']+box['width']/2,box['y']+box['height']/2);page.mouse.down();page.evaluate('window.motionTimer=setInterval(fireMotion,12)');page.wait_for_timeout(150)
   aim.evaluate("(el,end)=>el.dispatchEvent(new PointerEvent(end,{bubbles:true,pointerId:1}))",end)
   page.wait_for_timeout(120);stopped=count();page.wait_for_timeout(180);assert count()==stopped,end
   page.mouse.up();page.evaluate('clearInterval(window.motionTimer)')
  # Visibility transition while active immediately removes the listener and disarms.
  page.mouse.down();page.evaluate("Object.defineProperty(document,'hidden',{value:true,configurable:true});document.dispatchEvent(new Event('visibilitychange',{bubbles:true}));window.motionTimer=setInterval(fireMotion,12)")
  page.mouse.up();page.wait_for_timeout(90);hidden_count=count();page.wait_for_timeout(120);assert count()==hidden_count
  page.evaluate("clearInterval(window.motionTimer);delete document.hidden;document.dispatchEvent(new Event('visibilitychange',{bubbles:true}))")
  assert not page.locator('[data-action="gyro.aim"]').count()
  events=page.evaluate('AirLinkClient.diagnostics().events');moves=[e for e in events if e.get('event')=='command' and e.get('kind')=='move'];assert moves and all('dx' not in e and 'dy' not in e for e in moves)
  assert all('rotationRate' not in e for e in events)
  page.evaluate('AirLinkClient.toggleRecording()')
  page.locator('.tab[data-action="nav.home"]').click();page.wait_for_timeout(200);n=sum(k=='context-status' for k,_ in calls);page.wait_for_timeout(2100);assert sum(k=='context-status' for k,_ in calls)==n
  page.locator('.tab[data-action="nav.remote"]').click();assert not page.locator('[data-action="gyro.aim"]').count()
  assert not errors,errors;page.close()
 b.close()
print('PASS: production entry point, QR fragment stripped and manually submitted, separate static resources, explicit scope, fixed deck chords & pin, permission denial/grant, synthetic clutch/release, navigation cancels polling & gyro; Chromium HTTPS host fixture, no real input or sensors.')
