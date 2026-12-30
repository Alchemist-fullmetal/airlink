"""Two rapid notices in live React, then a confirmation modal. No device inputs."""
from pathlib import Path
s=Path('tests/sculpt_host.py').read_text().split("page.screenshot(path=str(out/'Home.png'))")[0]
s=s.replace("js=(w/m[1]).read_text().replace(","js=(w/m[1]).read_text().replace(\"ReactDOM.render(h(App),document.getElementById('root'));\",\"window.qaApp=ReactDOM.render(h(App),document.getElementById('root'));\").replace(")
s+="""
 page.wait_for_function("window.qaApp && !qaApp.state.launch")
 page.evaluate("()=>{qaApp.notice('First fixture');qaApp.notice('Second fixture')}")
 toast=page.get_by_role('status').filter(has_text='Second fixture')
 toast.wait_for();assert page.locator('.toast').count()==1
 assert toast.evaluate("el=>getComputedStyle(el).pointerEvents==='none'")
 for width,height in [(414,896),(896,414)]:
  page.set_viewport_size({'width':width,'height':height})
  page.wait_for_timeout(70)
  assert page.evaluate("()=>{const t=document.querySelector('.toast').getBoundingClientRect(), n=document.querySelector('.tabbar').getBoundingClientRect();return t.bottom<=n.top||t.top>=n.bottom;}"),"toast overlaps navigation"
 page.evaluate("qaApp.setState({modal:{title:'Confirm fixture',confirm(){}}})")
 page.get_by_role('dialog',name='Confirm fixture').wait_for()
 assert page.locator('.toast').count()==0
 assert not errors,errors
 print('PASS: one latest notice; noninteractive; no nav overlap in portrait/landscape; hidden during modal.')
 b.close()
"""
exec(compile(s,__file__,'exec'))
