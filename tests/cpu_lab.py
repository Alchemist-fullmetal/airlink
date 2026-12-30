"""Linux only. Report one synthetic fixture's process CPU and peak RSS; excludes compiler."""
import sys,time,resource,subprocess,json
exe=sys.argv[1];start=time.monotonic();p=subprocess.run([exe,'-test.run=^$','-test.bench=^BenchmarkUpload8MiB$','-test.benchtime=10x','-test.count=1'],capture_output=True,text=True,check=True)
r=resource.getrusage(resource.RUSAGE_CHILDREN);duration=time.monotonic()-start
print(json.dumps({'benchmark':'ten 8 MiB in-process handler uploads; no network/GPU or browser','wall_s':round(duration,4),'user_s':round(r.ru_utime,4),'system_s':round(r.ru_stime,4),'cpu_percent_one_core_basis':round((r.ru_utime+r.ru_stime)/duration*100,1),'max_rss_KiB':r.ru_maxrss,'result':p.stdout.splitlines()[-2].strip()}))
