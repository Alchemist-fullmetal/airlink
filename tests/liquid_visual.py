"""Verify the actual CSS motion policy using the existing mocked React fixture."""
from pathlib import Path
from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
# Reuse fixture construction, not the command interaction test itself.
exec(Path('tests/browser_mock.py').read_text().split('with sync_playwright() as p:')[0])
with sync_playwright() as p:
    browser=launch_browser(p)
    page=browser.new_page(viewport={'width':414,'height':896},device_scale_factor=1,is_mobile=True,has_touch=True)
    errors=[]
    page.on('pageerror',lambda e: errors.append(str(e)))
    page.set_content(html)
    page.get_by_placeholder('One-time code').fill('mock')
    page.get_by_role('button',name='Unlock controls').click()
    page.get_by_text('Your workspace',exact=True).wait_for()
    assert page.locator('.device-hero').evaluate("e=>getComputedStyle(e,'::before').animationName")=='liquid-drift'
    assert page.locator('.kit-hero-wave').evaluate("e=>getComputedStyle(e).animationName")=='flow-hero'
    assert page.get_by_role('button',name='Workspace Files').is_enabled()
    page.get_by_role('button',name='Open Keyboard',exact=True).dispatch_event('pointermove',{'clientX':200,'clientY':440,'pointerType':'touch'})
    assert page.get_by_role('button',name='Open Keyboard',exact=True).evaluate("e=>e.style.getPropertyValue('--mx')")
    page.emulate_media(reduced_motion='reduce')
    assert page.locator('.device-hero').evaluate("e=>getComputedStyle(e,'::before').animationName")=='none'
    assert page.locator('.kit-hero-wave').evaluate("e=>getComputedStyle(e).animationName")=='none'
    page.emulate_media(reduced_motion='no-preference')
    page.get_by_role('button',name='Workspace Remote').click()
    pad=page.get_by_role('group',name='Gesture touchpad')
    pad.wait_for()
    assert pad.evaluate("e=>getComputedStyle(e,'::before').animationName")=='none'
    assert pad.evaluate("e=>getComputedStyle(e).backdropFilter")=='none'
    assert pad.locator('.kit-wave').evaluate("e=>getComputedStyle(e).animationName")=='none'
    for width,height in [(320,568),(414,896),(896,414)]:
        page.set_viewport_size({'width':width,'height':height})
        assert page.evaluate('document.documentElement.scrollWidth<=innerWidth+1'), (width,height)
    assert not errors,errors
    print('PASS: liquid motion active; reduced motion respected; touchpad optical layer static; no horizontal overflow at three viewport sizes; zero page errors')
    browser.close()
