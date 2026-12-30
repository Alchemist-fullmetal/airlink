"""Exercise Orbit UI with the real App methods and a mocked Windows host.
No OS commands are executed; verify command payloads and permission gates."""
from pathlib import Path
from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
exec(Path('tests/browser_mock.py').read_text().split('with sync_playwright() as p:')[0])
html = html.replace("{session:'mock'}", "{session:'mock',permissions:window.testPermissions||{mouse:true,keyboard:true,media:true,read:true,upload:true,manage:true}}")
Path('verification').mkdir(exist_ok=True)
with sync_playwright() as p:
    browser=launch_browser(p)
    page=browser.new_page(viewport={'width':414,'height':896},device_scale_factor=1,is_mobile=True,has_touch=True)
    page.set_default_timeout(25000);errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
    def button(name):return page.get_by_role('button',name=name,exact=True)
    def snap(name):
        page.wait_for_function('!document.querySelector(".shared-layer")')
        page.screenshot(path='verification/'+name+'.png',animations='disabled',full_page=True)
    def nav(name):button('Workspace '+name).click()
    def verify(label,key,mods):
        before=page.evaluate('calls.length');button(label).click()
        page.wait_for_function('(n)=>calls.length===n+1&&!air.inputBusy',arg=before)
        assert page.evaluate('calls.at(-1).key')==key,(label,page.evaluate('calls.at(-1)'))
        assert page.evaluate('calls.at(-1).mods||[]')==mods
    page.set_content(html);page.get_by_placeholder('One-time code').fill('mock');snap('Pairing');button('Unlock controls').click()
    page.get_by_role('heading',name='Your workspace',exact=True).wait_for();page.wait_for_function('!air.wsOpening')
    assert page.locator('nav[aria-label="Workspace navigation"] button').count()==4
    snap('Home')
    assert page.locator('.kit-hero-wave animate').count()==3
    target=button('Open Keyboard');target.dispatch_event('pointerdown',{'pointerId':81,'pointerType':'touch','button':0,'clientX':200,'clientY':450})
    page.wait_for_function("Number(document.querySelector('[aria-label=\"Open Keyboard\"]').style.getPropertyValue('--press'))<.98")
    target.dispatch_event('pointerup',{'pointerId':81,'pointerType':'touch','button':0});page.wait_for_function("Number(document.querySelector('[aria-label=\"Open Keyboard\"]').style.getPropertyValue('--press'))>.995")
    verify('Quick Mute / unmute','mute',[]);verify('Quick Volume down','volumedown',[]);verify('Quick Volume up','volumeup',[]);verify('Quick Explorer','e',['win']);verify('Quick Desktop','d',['win'])
    button('Open Touchpad').click();page.get_by_role('group',name='Gesture touchpad').wait_for();snap('Touchpad')
    button('Fullscreen touchpad').click();assert page.locator('.orbit-primary').count()==0;snap('Touchpad-fullscreen');button('Exit fullscreen touchpad').click()
    button('Keyboard').click();page.get_by_text('Keyboard studio',exact=True).wait_for();snap('Keyboard');button('Live Desktop').click();assert button('Start streaming — not available').is_disabled();snap('Desktop-planned')
    nav('Control');snap('Control-Centre');button('Display').click();assert button('Brightness — not available').is_disabled();verify('Snipping tool','s',['win','shift']);button('All controls').click()
    button('Applications').click();snap('Applications');verify('Snap left','left',['win']);verify('Snap right','right',['win']);verify('Maximize','up',['win']);verify('Minimize / restore','down',['win']);verify('Switch app','tab',['alt']);verify('Explorer','e',['win']);verify('Desktop','d',['win']);assert button('Approved app launcher — not available').is_disabled()
    before=page.evaluate('calls.length');page.once('dialog',lambda dialog:dialog.dismiss());button('Close app').click();assert page.evaluate('calls.length')==before
    page.once('dialog',lambda dialog:dialog.accept());verify('Close app','f4',['alt']);button('All controls').click();button('Custom Studio').click();verify('Start slideshow','f5',[]);verify('Next slide','right',[]);verify('Previous slide','left',[]);verify('Black screen','b',[]);verify('End slideshow','escape',[]);button('All controls').click()
    button('Power').click();assert button('Shutdown — not available').is_disabled();before=page.evaluate('calls.length');page.once('dialog',lambda dialog:dialog.dismiss());button('Lock PC').click();assert page.evaluate('calls.length')==before;button('All controls').click()
    button('Media').click();page.get_by_text('Demo track').wait_for();snap('Media');assert button('Audio output — not available').is_disabled()
    nav('Home');button('Settings').click();snap('Settings');page.get_by_role('switch',name='Favourite Lock PC').click();assert page.evaluate('JSON.parse(localStorage.getItem("airlink-orbit-favourites")).includes("lock")');nav('Home');assert button('Quick Lock PC').is_enabled()
    # Real server response schema grants only media. No keyboard, pointer or file actions allowed.
    page.evaluate("air.closeSocket();air.session='';air.setState({authorized:false});window.testPermissions={mouse:false,keyboard:false,media:true,read:false,upload:false,manage:false}")
    page.get_by_placeholder('One-time code').fill('mock');button('Unlock controls').click();page.get_by_role('heading',name='Your workspace',exact=True).wait_for();assert button('Quick Explorer').is_disabled();assert button('Open Touchpad').is_disabled();assert button('Open Keyboard').is_disabled();assert button('Workspace Files').is_disabled();assert button('Quick Volume up').is_enabled()
    nav('Control');button('Power').click();assert button('Lock PC').is_disabled();before=page.evaluate('calls.length');page.evaluate("air.orbitAction('Lock PC','keyboard',{kind:'key',key:'l',mods:['win']})");assert page.evaluate('calls.length')==before;button('All controls').click();button('Media').click();page.get_by_text('Demo track').wait_for();nav('Home')
    page.emulate_media(reduced_motion='reduce');assert page.locator('.kit-hero-wave').evaluate('e=>e.animationsPaused()');
    for width,height in [(320,568),(414,896),(896,414)]:
        page.set_viewport_size({'width':width,'height':height});assert page.evaluate('document.documentElement.scrollWidth<=innerWidth+1'),(width,height)
    assert not errors,errors
    print('PASS: four-tab navigation, real payload mappings, confirmation cancel/accept, unavailable controls, restricted capabilities, spring response, fullscreen, favorites, reduced motion, viewport widths; zero page errors')
    browser.close()
