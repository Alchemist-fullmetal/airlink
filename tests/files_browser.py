"""Browser simulation of file UI; the real Go file handler is covered by files_test.go."""
from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
from pathlib import Path
import json, mimetypes
web=Path('web')
files={'Projects':None,'Project report.pdf':b'%PDF-test','photo.jpg':b'photo'}
sub={'readme.txt':b'AirLink test'}
state={'approved':False,'generation':1}
Path('previews').mkdir(exist_ok=True)
with sync_playwright() as p:
 b=launch_browser(p)
 page=b.new_page(viewport={'width':414,'height':896},device_scale_factor=1,is_mobile=True,has_touch=True,accept_downloads=True)
 errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
 page.set_default_timeout(5000)
 page.on("console",lambda m:print("CONSOLE",m.type,m.text,flush=True))
 html='<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><style>'+ (web/'style.css').read_text()+'</style><div id="root"></div>'
 mock=r"""<script>
 const mem=new Map();Object.defineProperty(window,'localStorage',{value:{getItem:k=>mem.get(k)||null,setItem:(k,v)=>mem.set(k,String(v)),removeItem:k=>mem.delete(k)}});
 window.approved=false;window.denyKeep=false;window.keeps=0;const files={'Projects':null,'Project report.pdf':'%PDF-test','photo.jpg':'photo'},sub={'readme.txt':'AirLink test'};window.sub=sub;
 window.WebSocket=class{constructor(){this.readyState=0;setTimeout(()=>this.onclose?.(),0)}close(){this.readyState=3}};window.fetch=async (url,opt)=>{let p=String(url),q=opt?.body instanceof Blob?{}:JSON.parse(opt?.body||'{}'),d={ok:true};if(p.endsWith('keep')){window.keeps++;if(window.denyKeep)return {ok:false,status:403,json:async()=>({})}};if(p.includes('files-upload?')){window.savedReplay=JSON.parse(await opt.body.text());d={ok:true,bytes:opt.body.size,location:'C:/Users/Test/AirLink Shared/replay.airtrace.json'};return {ok:true,status:200,json:async()=>d}};if(p.endsWith('ping'))d={ok:true,mode:'wifi-router',adapter:'Test Wi-Fi',serverIP:'127.0.0.1'};else if(p.endsWith('endpoints'))d={endpoints:[{url:'https://demo.invalid/',mode:'wifi-router'}],controls:true};else if(p.endsWith('baseline.json'))d=[];else if(p.endsWith('pair'))d={session:'mock'};else if(p.endsWith('files-status'))d={enabled:window.approved,label:'AirLink Shared',location:'C:/Users/Test/AirLink Shared',generation:1,maxBytes:134217728};else if(p.endsWith('files-list')){let items=q.path.length?sub:files;d={label:'AirLink Shared',location:'C:/Users/Test/AirLink Shared/'+q.path.join('/'),entries:Object.entries(items).map(([name,v])=>({name,directory:v===null,size:v===null?0:v.length})),generation:1,maxBytes:134217728}}return {ok:true,status:200,json:async()=>d}};
 const realCreate=URL.createObjectURL.bind(URL);URL.createObjectURL=b=>{window.lastBlob=b;return realCreate(b)};HTMLAnchorElement.prototype.click=function(){window.lastDownload=this.download};
 window.XMLHttpRequest=class{constructor(){this.upload={};this.status=0}open(m,u){this.url=u}setRequestHeader(){}abort(){this.onabort?.()}async send(body){let u=new URL(this.url);if(u.pathname.endsWith('files-upload')){let q=JSON.parse(u.searchParams.get('target'));let items=q.path.length?sub:files;items[u.searchParams.get('name')]=await body.text();this.upload.onprogress?.({loaded:body.size});this.responseText=JSON.stringify({ok:true,bytes:body.size,location:'C:/Users/Test/AirLink Shared/'+q.path.concat(u.searchParams.get('name')).join('/')});}else{let q=JSON.parse(body),items=q.path.length>1?sub:files;this.response=new Blob([items[q.path.at(-1)]]);this.onprogress?.({loaded:this.response.size})}this.status=200;this.onload?.()}};
 </script>"""
 for f in ['sculpt/vendor/react.min.js','sculpt/vendor/react-dom.min.js']:html+='<script>'+ (web/f).read_text().replace('</script','<\\/script')+'</script>'
 html+=mock+'<script>'+ (web/'app.js').read_text().replace("new URL('./', location.href).href","'https://demo.invalid/'").replace("ReactDOM.render(h(App), document.getElementById('root'));","window.air=ReactDOM.render(h(App), document.getElementById('root'));").replace('</script','<\\/script')+'</script>'
 page.set_content(html);page.get_by_text('Connected',exact=True).first.wait_for();page.get_by_placeholder('One-time code').fill('mock');page.get_by_role('button',name='Unlock controls').click();page.get_by_role('button',name='Open Files',exact=True).click();page.get_by_text('Share a folder',exact=True).wait_for();page.screenshot(path='previews/AirLink-v060-file-approval.png',full_page=True)
 page.evaluate('window.approved=true');page.get_by_role('button',name='Refresh',exact=True).click();page.get_by_role('button',name='Open Projects',exact=True).wait_for();page.wait_for_timeout(400);page.screenshot(path='previews/AirLink-v060-files.png',full_page=True)
 page.get_by_placeholder('Search this folder').fill('photo');assert page.get_by_role('button',name='Download photo.jpg').count()==1;assert page.get_by_role('button',name='Open Projects').count()==0;page.get_by_placeholder('Search this folder').fill('');page.get_by_role('button',name='Open Projects').click();page.get_by_role('button',name='Download readme.txt').wait_for();
 page.get_by_role('button',name='Download readme.txt').click();page.wait_for_function('window.lastDownload === \"readme.txt\"');assert page.evaluate('window.lastBlob.text()')=='AirLink test'
 # Simulate the picker causing a visibility change, with file selection arriving before resume.
 page.evaluate("Object.defineProperty(document,'hidden',{configurable:true,get:()=>window.testHidden}); window.testHidden=true; document.dispatchEvent(new Event('visibilitychange'))")
 assert page.evaluate("air.session==='mock'&&air.state.status==='paused'&&!air.wsReady&&!air.dragHeld")
 page.locator('input[type=file]').set_input_files({'name':'phone.txt','mimeType':'text/plain','buffer':b'from phone'})
 assert page.evaluate("!('phone.txt' in window.sub)")
 page.evaluate("window.testHidden=false; document.dispatchEvent(new Event('visibilitychange'))")
 page.wait_for_function("air.state.authorized&&air.state.status==='online'&&window.keeps>0")
 assert page.evaluate("!('phone.txt' in window.sub)");page.wait_for_timeout(600);page.screenshot(path='previews/Flow-send-review.png',full_page=True);page.get_by_role('button',name='Send 1 file to PC',exact=True).click();page.get_by_text('1 of 1 files confirmed saved on your PC.').wait_for();page.get_by_role('button',name='Browse PC',exact=True).click();page.get_by_role('button',name='Download phone.txt').wait_for();assert page.evaluate('window.sub[\"phone.txt\"]')=='from phone';page.get_by_role('button',name='Transfers',exact=True).click();page.get_by_text('Saved on PC',exact=False).wait_for();page.get_by_text('C:/Users/Test/AirLink Shared/Projects/phone.txt',exact=True).wait_for();page.get_by_role('button',name='Home',exact=True).click();page.get_by_role('button',name='Open Files',exact=True).click();page.get_by_role('button',name='Transfers',exact=True).click();page.get_by_text('C:/Users/Test/AirLink Shared/Projects/phone.txt',exact=True).wait_for();page.wait_for_timeout(400);page.screenshot(path='previews/AirLink-v060-transfer.png',full_page=True);page.get_by_role('button',name='Browse PC',exact=True).click()
 assert page.evaluate("JSON.parse(localStorage.getItem('airlink-transfer-history')).some(x=>x.name==='phone.txt')")
 page.evaluate('''() => {const old=fetch;window.fetch=async (url,opt)=>{
   if(url.endsWith('files-status')){const r=await old(url,opt);const d=await r.json();return {ok:true,status:200,json:async()=>({...d,manage:true,recordings:2,roots:[d,{generation:2,label:'Recordings',location:'C:/Recordings'}]})}}
   if(url.endsWith('files-mkdir')||url.endsWith('files-copy')){window.lastManage={url,body:JSON.parse(opt.body)};return {ok:true,status:200,json:async()=>({ok:true,location:'C:/Recordings/readme.txt'})}};if(url.endsWith('files-search'))return {ok:true,status:200,json:async()=>({entries:[{name:'readme.txt',directory:false,size:12,path:['Projects','readme.txt']}]})};
   if(url.endsWith('files-preview'))return {ok:true,headers:new Headers({'Content-Type':'text/plain'}),text:async()=>'<b>preview text</b>'};
   return old(url,opt);
 }}''')
 page.get_by_role('button',name='Refresh',exact=True).click()
 page.get_by_role('combobox',name='Windows folder').select_option('2')
 page.get_by_role('combobox',name='Windows folder').select_option('1')
 page.get_by_placeholder('Search this folder').fill('readme')
 page.get_by_role('button',name='Search subfolders').click()
 page.get_by_role('button',name='Preview readme.txt').click()
 page.get_by_text('<b>preview text</b>',exact=True).wait_for()
 page.get_by_role('button',name='Close preview').click()
 page.get_by_role('checkbox',name='Select readme.txt').check()
 page.get_by_role('button',name='Copy selected').click();page.get_by_role('combobox',name='Windows folder').select_option('2');page.get_by_role('button',name='Copy here').click();page.get_by_text('Copied to C:/Recordings/readme.txt').wait_for();assert page.evaluate('lastManage.body.target===2');page.get_by_role('button',name='+ New folder').click();page.get_by_placeholder('Folder name').fill('New project');page.get_by_role('button',name='Create',exact=True).click();page.get_by_text('Folder created: New project').wait_for();assert page.evaluate('lastManage.body.name==="New project"');page.get_by_role('button',name='Transfers',exact=True).click();page.get_by_text('Recent transfers',exact=True).wait_for();page.screenshot(path='previews/AirLink-v064-transfers.png',full_page=True)
 page.get_by_role('button',name='Home',exact=True).click();page.get_by_role('button',name='Open Touchpad',exact=True).click();page.get_by_role('button',name='Remote settings').click();page.get_by_role('button',name='Start recording').click();page.get_by_role('checkbox',name='Save automatically to approved PC folder when stopped').check();page.get_by_role('button',name='Stop recording').click();page.get_by_text('Saved on PC: C:/Users/Test/AirLink Shared/replay.airtrace.json',exact=True).wait_for();assert page.evaluate('window.savedReplay.format')=='airlink-replay';assert page.evaluate('window.savedReplay.events.some(e=>e.event==="stop")');# Host revocation must win over an otherwise brief visibility pause.
 page.evaluate("window.testHidden=true; document.dispatchEvent(new Event('visibilitychange'));window.denyKeep=true;window.testHidden=false;document.dispatchEvent(new Event('visibilitychange'))")
 page.wait_for_function("!air.session&&!air.state.authorized")
 # A long background interval must not refresh even a token the mock would accept.
 page.evaluate("window.denyKeep=false; air.session='mock'; air.setState({authorized:true,status:'online'});window.testHidden=true;document.dispatchEvent(new Event('visibilitychange'));air.hiddenAt=Date.now()-15001;window.keepsBefore=window.keeps;window.testHidden=false;document.dispatchEvent(new Event('visibilitychange'))")
 page.wait_for_function("!air.session&&!air.state.authorized")
 assert page.evaluate("window.keeps===window.keepsBefore")
 assert not errors,errors
 print('PASS: short picker hide preserves session; denied host keep and long background force re-pair')
 print('PASS: mock browser approval, file navigation, search, byte-matching download, upload, completed transfer UI, no page errors')
 b.close()
