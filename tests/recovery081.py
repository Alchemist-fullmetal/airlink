"""Production Sculpt frontend, synthetic host: two lost finish ACKs then same-job recovery."""
from pathlib import Path
s=Path('tests/sculpt_host.py').read_text()
s=s[:s.index("page.screenshot(path=str(out/'Home.png'))")]
start="if(k==='files-chunk-finish')d="
assert start in s
s=s.replace(start,"if(k==='files-chunk-finish'&&++window.finishTries<=2)throw Error('synthetic lost receipt');"+start)
s+="""
 page.evaluate("()=>{window.finishTries=0;window.testFinish=AirLinkClient.file('files-upload',{destination:{generation:1,path:[]},files:[new File(['test'],'fixture.txt')]});}")
 page.wait_for_function("AirBackend.snapshot().transfers.some(t=>t.status==='Paused')")
 assert page.evaluate("async()=>{const j=AirBackend.snapshot().transfers.find(t=>t.status==='Paused');await AirLinkClient.invoke('transfer.resume',{id:j.id});return (await testFinish).ok}")
 assert page.evaluate("calls.filter(x=>x[0]==='files-chunk-begin').length===1 && calls.filter(x=>x[0]==='files-chunk-write').length===1 && new Set(calls.filter(x=>x[0]==='files-chunk-finish').map(x=>x[1].id)).size===1 && finishTries===3")
 assert not errors,errors
 print('PASS: two lost final receipts; manual resume completed original job without rewriting or republishing.')
 b.close()
"""
exec(compile(s,__file__,'exec'))
