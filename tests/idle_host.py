"""Linux diagnostic host idle sample, no input controller, user desktop, pairing or GPU."""
from pathlib import Path
import tempfile, subprocess, threading, queue, sys, time, os, statistics, json
with tempfile.TemporaryDirectory(prefix="airlink-idle-") as temp:
    env=dict(os.environ,HOME=temp,XDG_CONFIG_HOME=temp,XDG_DATA_HOME=temp)
    p=subprocess.Popen([sys.argv[1],'-diagnostic','-listen','127.0.0.1','-port','0'],env=env,
                       stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    q=queue.Queue()
    threading.Thread(target=lambda:[q.put(x) for x in p.stdout],daemon=True).start()
    def snap():
        fields=Path(f'/proc/{p.pid}/stat').read_text().split(') ')[1].split()
        status=Path(f'/proc/{p.pid}/status').read_text().splitlines()
        rss=int(next(x.split()[1] for x in status if x.startswith('VmRSS:')))*1024
        return time.monotonic(),(int(fields[11])+int(fields[12]))/os.sysconf('SC_CLK_TCK'),rss
    try:
        while True:
            if 'https://127.0.0.1:' in q.get(timeout=15):break
        time.sleep(1);a=snap();rows=[]
        for i in range(10):
            time.sleep(1);rows.append(snap())
        b=rows[-1]
        print(json.dumps({'scope':'Linux loopback diagnostic binary, no paired phone or OS capture/input','seconds':round(b[0]-a[0],3),'cpu_percent_one_core':round(100*(b[1]-a[1])/(b[0]-a[0]),3),'median_rss_MiB':round(statistics.median(x[2] for x in rows)/1048576,2),'max_rss_MiB':round(max(x[2] for x in rows)/1048576,2)}))
    finally:
        if p.poll() is None:
            p.stdin.write('0\n');p.stdin.flush()
            try:p.wait(timeout=8)
            except subprocess.TimeoutExpired:p.kill();p.wait();raise
