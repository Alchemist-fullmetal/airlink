"""Offline summary of AirLink trace revisions 1–4 (schema 1). Never executes actions."""
import argparse, json, math, statistics
from collections import Counter
from pathlib import Path
p=argparse.ArgumentParser();p.add_argument('trace',type=Path);args=p.parse_args()
if args.trace.stat().st_size>12_000_000:raise SystemExit('Trace exceeds 12 MB')
d=json.loads(args.trace.read_text(encoding='utf-8-sig'));e=d.get('events',[])
if d.get('format')!='airlink-replay' or d.get('schema')!=1 or not isinstance(e,list) or not 1<=len(e)<=20000:raise SystemExit('Invalid trace')
last=-1
for x in e:
 t=x.get('t');
 if not isinstance(t,(int,float)) or not math.isfinite(t) or t<last:raise SystemExit('Invalid event time')
 last=t

def timing(items):
 v=sorted(x['ms'] for x in items if isinstance(x.get('ms'),(int,float)) and math.isfinite(x['ms']) and x['ms']>=0)
 return {'count':len(v),'median_ms':statistics.median(v),'p95_ms':v[math.ceil(len(v)*.95)-1],'max_ms':v[-1]} if v else {'count':0}
cmd=[x for x in e if x.get('event')=='command'];frames=[x for x in e if x.get('event')=='desktop-frame'];good=[x for x in frames if x.get('ok') is True];chunks=[x for x in e if x.get('event')=='file-chunk'];
report={'version':d.get('version'),'build':d.get('meta',{}).get('build'),'trace_revision':d.get('meta',{}).get('traceRevision',1),'truncated':bool(d.get('truncated')),'duration_seconds':last/1000,'events':dict(Counter(x.get('event') for x in e)),'commands':{'successes':sum(x.get('ok') is True for x in cmd),'failures':sum(x.get('ok') is False for x in cmd),'latency':timing([x for x in cmd if x.get('ok') is True])},'desktop':{'received':len(good),'failed':len(frames)-len(good),'presented':sum(x.get('event')=='desktop-presented' for x in e),'frame_fetch':timing(good),'jpeg_bytes':sum(x.get('bytes',0) for x in good),'geometry_events':[x for x in e if x.get('event')=='desktop-geometry']},'files':{'chunk_timing':timing(chunks),'failed_chunks':sum(x.get('ok') is False for x in chunks),'transfers':[x for x in e if x.get('event')=='file-transfer'],'progress':[x for x in e if x.get('event')=='file-progress']},'markers':[x for x in e if x.get('event')=='mark'],'connection_transitions':[x for x in e if x.get('event') in ('connection','transport','network-transition','session-recovery')], 'resources':[x for x in e if x.get('event')=='resources'], 'input_backpressure':[x for x in e if x.get('event')=='input-backpressure'], 'limitations':'Client-side timestamps; not end-to-end latency, actual GPU FPS, desktop video, or replay of Windows operations. Missing events are not evidence that the feature failed.'}
report['desktop'].update({'capture_engines':dict(Counter(x['engine'] for x in good if x.get('engine') in ('dxgi','gdi'))),'unchanged':sum(x.get('event')=='desktop-unchanged' for x in e),'capture_time':timing([{'ms':x['captureMs']} for x in good if 'captureMs' in x]),'encode_time':timing([{'ms':x['encodeMs']} for x in good if 'encodeMs' in x])})
print(json.dumps(report,indent=2))
