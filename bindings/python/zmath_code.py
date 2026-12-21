"""ZPython host bindings. The only prerequisite is zmath on PATH."""
import json
import os
import subprocess
from threading import Lock

def _plain(x):
    if hasattr(x, "tolist"):
        return x.tolist()
    if isinstance(x, tuple):
        return list(x)
    return x

class ZMath:
    """Reuse one local bridge. The caller owns its libraries, files and credentials."""
    def __init__(self, executable=None):
        env = dict(os.environ)
        env.pop("OPENAI_API_KEY", None)
        self.proc = subprocess.Popen([executable or os.environ.get("ZMATH","zmath"), "bridge"],
            stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
            encoding="utf8", env=env)
        self.lock = Lock()

    def request(self, source, *args, entry="main", language="zm", action="run"):
        values = [_plain(a) for a in args]
        request = dict(action=action, source=source, entry=entry, language=language,
            args=[x for x in values if not isinstance(x,list)],
            vectors=[x for x in values if isinstance(x,list)])
        body = json.dumps(request, allow_nan=False, ensure_ascii=False,separators=(',',':'))
        if len(body.encode()) > 2*1024*1024:
            raise ValueError("split input into smaller batches")
        with self.lock:
            self.proc.stdin.write(body+"\n")
            self.proc.stdin.flush()
            line = self.proc.stdout.readline()
        if not line:
            raise RuntimeError("zmath bridge closed")
        reply=json.loads(line)
        if not reply["ok"]:
            raise ValueError(reply["error"])
        return reply

    def call(self, source, *args, **options):
        return self.request(source,*args,**options)["value"]

    def dot(self, a, b):
        return self.call("fn main(a: vec,b: vec) -> i64 {return dot(a,b);}", a,b)

    def translate(self, text, language="py"):
        return self.request(text,action="translate",language=language)["source"]

    def close(self):
        self.proc.stdin.close()
        try:
            self.proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.proc.kill()
            self.proc.wait()
        self.proc.stdout.close()

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        self.close()
