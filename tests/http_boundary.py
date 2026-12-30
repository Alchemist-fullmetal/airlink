"""Real local HTTP/WebSocket upgrade boundary test, diagnostic host only."""
import ssl, base64, http.client, os, queue, re, socket, subprocess, tempfile, threading
from pathlib import Path
with tempfile.TemporaryDirectory() as d:
    exe=Path(d)/('airlink.exe' if os.name=='nt' else 'airlink')
    subprocess.run(['go','build','-o',str(exe),'.'],check=True)
    p=subprocess.Popen([str(exe),'-listen','127.0.0.1','-port','0','-diagnostic'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    try:
        q=queue.Queue()
        threading.Thread(target=lambda:[q.put(line) for line in p.stdout],daemon=True).start()
        cert=None
        while True:
            line=q.get(timeout=10)
            if line.startswith("Trust certificate"):cert=line.split(": ",1)[1].strip()
            m=re.search(r'https://(127\.0\.0\.1:\d+)(/[a-f0-9]{32}/)',line)
            if m:break
        host,base=m.groups();origin='https://'+host;port=int(host.split(':')[-1]);assert cert
        ctx=ssl.create_default_context(cadata=ssl.DER_cert_to_PEM_cert(Path(cert).read_bytes()))
        try:
            c=http.client.HTTPSConnection('127.0.0.1',port,timeout=4);c.request('GET',base);c.getresponse();raise AssertionError('untrusted cert accepted')
        except ssl.SSLCertVerificationError:pass
        finally:c.close()
        c=http.client.HTTPConnection('127.0.0.1',port,timeout=4);c.request('GET',base);r=c.getresponse();assert r.status!=200;r.read();c.close()
        def req(path,headers=None):
            c=http.client.HTTPSConnection('127.0.0.1',port,timeout=4,context=ctx);c.request('GET',path,headers=headers or {});r=c.getresponse();out=(r.status,dict(r.getheaders()));r.read();c.close();return out
        st,headers=req(base);assert st==200;assert 'wss://'+host in headers['Content-Security-Policy'];assert ' ws: ' not in headers['Content-Security-Policy'];assert "default-src 'none'" in headers['Content-Security-Policy']
        assert req('/ping')[0]==404
        st,response=req(base+'ping',{'Origin':origin})
        assert st==200 and 'X-AirLink-Chunk-SHA256' in response['Access-Control-Expose-Headers']
        c=http.client.HTTPSConnection('127.0.0.1',port,timeout=4,context=ctx)
        c.request('OPTIONS',base+'desktop-frame',headers={'Origin':origin,'Access-Control-Request-Method':'POST'})
        rr=c.getresponse();assert rr.status==204 and rr.getheader('Access-Control-Allow-Origin')==origin;rr.read();c.close()
        c=http.client.HTTPSConnection('127.0.0.1',port,timeout=4,context=ctx)
        c.request('OPTIONS',base+'context-status',headers={'Origin':origin,'Access-Control-Request-Method':'POST'})
        rr=c.getresponse();assert rr.status==204;rr.read();c.close()
        c=http.client.HTTPSConnection('127.0.0.1',port,timeout=4,context=ctx)
        c.request('POST',base+'context-status',body='{}',headers={'Origin':origin,'Content-Type':'application/json'})
        rr=c.getresponse();assert rr.status==403 and not rr.read();c.close()
        print('PASS: real TLS context preflight and default denial')
        print('PASS: approved-origin preflight and actual-response integrity header exposure')
        assert req(base+'ping',{'Host':'evil.invalid'})[0]==403
        assert req(base+'ping',{'Origin':'http://evil.invalid'})[0]==403
        ws={'Upgrade':'websocket','Connection':'Upgrade','Sec-WebSocket-Version':'13','Sec-WebSocket-Key':'dGhlIHNhbXBsZSBub25jZQ=='}
        assert req(base+'ws',ws)[0]==403
        assert req(base+'ws',dict(ws,Origin='http://evil.invalid'))[0]==403
        assert req(base+'ws?session=x',dict(ws,Origin=origin))[0]==403
        with ctx.wrap_socket(socket.create_connection(('127.0.0.1',port),timeout=4),server_hostname='127.0.0.1') as s:
            request='GET '+base+'ws HTTP/1.1\r\nHost: '+host+'\r\nOrigin: '+origin+'\r\n'+''.join(f'{k}: {v}\r\n' for k,v in ws.items())+'\r\n'
            s.sendall(request.encode());r=s.makefile('rb');assert b'101' in r.readline()
            while r.readline()!=b'\r\n':pass
            payload=b'{"session":"invalid","seq":1}';mask=b'ABCD';s.sendall(bytes([0x81,0x80|len(payload)])+mask+bytes(v^mask[i%4] for i,v in enumerate(payload)));assert r.read(1)==b'\x88'
        print('PASS: real TLS diagnostic server, untrusted certificate and plaintext rejection, secret route, Host/Origin, exact CSP, query-free WS, unauthenticated close')
    finally:
        # Exercise deterministic CLI shutdown rather than killing the process.
        if p.poll() is None:
            p.stdin.write('0\n');p.stdin.flush()
            try:p.wait(timeout=8)
            except subprocess.TimeoutExpired:p.kill();p.wait();raise
    p2=subprocess.Popen([str(exe),'-listen','127.0.0.1','-port','0','-diagnostic'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    try:
        output,_=p2.communicate('2\n',timeout=12)
        assert p2.returncode==0 and 'Choose allowed features' in output,output
        print('PASS: permission-selection EOF triggers complete CLI shutdown')
    finally:
        if p2.poll() is None:p2.kill();p2.wait()
