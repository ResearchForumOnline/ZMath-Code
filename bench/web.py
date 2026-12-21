"""Sequential HTTP/1.1 keep-alive, identical static bytes on loopback only. Requires NGINX_BIN and ZMATH."""
from pathlib import Path
import http.client as http, subprocess as sp, tempfile, socket, os, time,statistics,json
root=Path(__file__).resolve().parents[1]
z=os.environ.get('ZMATH','zmath')
nginx=os.environ.get('NGINX_BIN','nginx')
opts={'creationflags':getattr(sp,'CREATE_NO_WINDOW',0)}
with tempfile.TemporaryDirectory() as d:
    d=Path(d).resolve()
    (d/'logs').mkdir()
    (d/'temp').mkdir()
    sp.run([z,'web',root/'examples/website.zm','-o',d/'index.html'],check=True,**opts)
    page=(d/'index.html').read_bytes()
    with socket.socket() as s:
        s.bind(('127.0.0.1',0))
        port=s.getsockname()[1]
    conf=f"""worker_processes 1;
daemon off;
master_process off;
error_log logs/error.log;
pid logs/http.pid;
events {{ worker_connections 128; }}
http {{
 access_log off;
 keepalive_requests 10000;
 server {{
  listen 127.0.0.1:{port};
  root "{d.as_posix()}";
  location = / {{ try_files /index.html =404; }}
 }}
}}"""
    (d/'loopback.conf').write_text(conf)
    def launch(*cmd):
        return sp.Popen(cmd,cwd=d,stdout=sp.PIPE,stderr=sp.PIPE,**opts)
    procs=[]
    streams={}
    try:
        p=launch(z,'preview','index.html','--no-open')
        procs.append(p)
        from urllib.parse import urlsplit
        address=urlsplit(p.stdout.readline().decode().strip().split()[-1])
        zport=address.port
        q=launch(nginx,'-p',d.as_posix()+'/','-c','loopback.conf')
        procs.append(q)
        for name,number in [('NGINX',port),('ZMath preview',zport)]:
            for retry in range(80):
                try:
                    c=http.HTTPConnection('127.0.0.1',number,timeout=3)
                    c.connect()
                    streams[name]=c
                    break
                except OSError:
                    if q.poll() is not None:raise RuntimeError(q.stderr.read())
                    time.sleep(.05)
            else: raise RuntimeError("startup failed")
        data={k:[] for k in streams}
        for i in range(10):
            for k in list(streams)[::1 if i%2==0 else -1]:
                c=streams[k]
                sock=c.sock
                begin=time.perf_counter()
                for _ in range(400):
                    c.request('GET','/' if k=='NGINX' else address.path)
                    r=c.getresponse()
                    assert r.status==200 and r.read()==page and c.sock is sock
                value=400/(time.perf_counter()-begin)
                if i:data[k].append(round(value,2))
        print(len(page),{k:statistics.median(v) for k,v in data.items()})
        dest=root/'build'/'bench'
        dest.mkdir(parents=True,exist_ok=True)
        (dest/'web.json').write_text(json.dumps({'bytes':len(page),'requests_per_second':data},indent=2)+'\n')
    finally:
        for c in streams.values():c.close()
        for p in procs:
            if p.poll() is None:p.terminate()
            p.wait(timeout=5)
