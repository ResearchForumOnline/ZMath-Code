"""Compare exported numeric code with source, including fast paths and their guards."""
from pathlib import Path
import os,random,subprocess as sp,sys,tempfile,json
base=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(base/'bindings'/'python'))
from zmath_code import ZMath
z=os.environ.get('ZMATH','zmath')
rng=random.Random(99739)
HITS=0
def run(*cmd):
    return sp.run(cmd,capture_output=True,timeout=100)
with tempfile.TemporaryDirectory() as tmp, ZMath(z) as lib:
    def test(src,vectors,optimized=None):
        global HITS
        path=Path(tmp)/('case%d.zm'%HITS)
        path.write_text(src,encoding='utf8')
        out=path.with_suffix('.exe' if os.name=='nt' else '.bin')
        c=path.with_suffix('.c')
        emitted=run(z,'emit-c',path,'-o',c)
        assert emitted.returncode==0,emitted.stderr
        if optimized is not None:
            assert ('Parallel recurrence' in c.read_text())==optimized
        compiled=run(z,'fast',path,'-o',out)
        assert compiled.returncode==0,compiled.stderr
        for v in vectors:
            result=run(out,*map(str,v))
            try:
                r=lib.request(src,*v)
            except ValueError:
                assert result.returncode!=0,(src,v)
            else:
                expected=(r["output"]+('' if r['value'] is None else str(r['value'])+'\n')).encode()
                assert result.returncode==0 and result.stdout.replace(b'\r\n',b'\n')==expected,(src,v,result.stderr,result.stdout[:110],expected[:110])
            HITS+=1
    for fname,vs in [('zero',[[]]),('codebook',[[]]),('geometry',[[]]),('app',[[4,8],[89,2],[-3,2]]),('functions',[[5],[20],[50000]]),('distance',[[3],[8000]])]:
        test((base/'examples'/f'{fname}.zm').read_text(encoding='utf8'),vs)
    test("""fn main(n:i64,mask:i64) -> i64:
    let a=zeros(32)
    let b=zeros(32)
    for i in range(32):
        a[i]=v14(i)
        b[i]=v14(31-i)
    a[31]=a[31]^n
    return zalign(a,b) + value5(zreflect(from14(a[0]),mask))
""",[[0,0],[0,7],[1,2],[0,8],[0,-1]])
    test("fn main(a:i64,b:i64)->i64 { return value5(pair(a,b)); }",
         [[a,b] for a in range(-1,7) for b in range(-1,7)])
    test('fn main(n:i64){print!("<b>",n,"</b>");print!(" ✓");print(n,n);print!("end");}',[[0],[1],[-42],[1234567]])
    for k,m in [(48271,2147483647),(1,2147483647),(2147483646,2147483647),(2147483647,2147483647),(17,127),(3,65535),(1,9),(23,271),(2147483647,19999)]:
        src=f"""fn main(n:i64,seed:i64) -> i64:
    let a=zeros(n)
    for i in range(n):
        seed=(seed*{k})%{m}
        a[i]=v14(seed%32)
    for i in range(n):
        print(a[i])
    return seed
"""
        test(src,[[n,rng.randrange(1,m)] for n in [*range(25),*range(30,35),47,63,64,65,127,128,129,1025,4099]]+[[17,-19],[19,m+3],[33,0],[34,9223372036854775807]],True)
    test("fn main(x:i64)->i64 {print(x);return x;}",[[x] for x in (0,1,-1,10,-100,2**63-1,-2**63)])
    # Check every word for non-benchmark recurrences. A dropped lane, swapped
    # halves or use of a payload in place of full state must change the output.
    test("""fn main(n:i64,seed:i64)->i64 {
      let a=zeros(n);
      for i in range(n){seed=(seed*16807)%2147483647;a[i]=v14(seed%32);}
      for i in range(n){print(a[i]);}return seed;
    }""",[[n,k] for n in (31,32,33,96,4097) for k in (0,1,2,2147483645,2147483646)],True)
    # Exercise all-valid, all-invalid and mixed blocks, including a broken
    # word in the scalar remainder and an invalid histogram input.
    test("""fn main(n:i64,first:i64,step:i64)->i64 {
      let a=zeros(n);
      for i in range(n){a[i]=v14(i%32);}
      for i in range(first,n,step){a[i]=a[i]^8;}
      print(zinvalid(a));
      if zinvalid(a)==0 {return zmirrors(a);}
      return zinvalid(a);
    }""",[[n,first,step] for n in (4095,4096,4097,8191,8192,8193,65539)
          for first,step in ((n,1),(0,1),(0,3),(n-1,1),(15,29),(4095,4096))])
    test("""fn main(n:i64,offset:i64)->i64 {
      let a=zeros(n);for i in range(n){a[i]=v14(i%32);}
      a[offset]=a[offset]^16; return zdist(a);
    }""",[[8195,i] for i in (0,1,2,3,4095,4096,8191,8192,8194)])
    for transform in ("zdist(a)","zmirrors(a)","value5(zcenter(a))"):
        test("fn main(n:i64)->i64 {let a=zeros(n);for i in range(n){a[i]=v14(17);}return "+transform+";}",[[n] for n in (1,511,512,513,514,515,516,9999,65537)])
    test("fn main(a:i64,b:i64){print(a/b,a%b,a//b,a*b,a+b,a-b);}",[[x,y] for x in (0,-1,1,42,-42,-2**63,2**63-1) for y in (-19,-1,0,1,17)])
    test("fn main(n:i64)->i64 {let a=zeros(n);let b=a; for i in range(n){b[i]=i-10;} return dot(a,b);}",[[0],[1],[9],[999],[4096]])
    test("fn main(a:z5,b:z5){print(~a,a+b,a-b,a*b,a&b,a|b,a^b);}",[[i,31-i] for i in range(32)])
    test("fn main(n:i64,seed:i64)->i64{for i in range(n){seed=seed*5%97;seed+=1;}return seed;}",[[i,19] for i in (0,1,8,13,197)],False)
    test("fn main(n:i64)->i64{let a=zeros(7);for i in range(n){a[i]=v14(i%32);}return zdist(a);}",[[1],[7],[8],[31]])
    test("fn main() {let a=zeros(70000); for i in range(len(a)){a[i]=v14(4);}let h=zhist(a);print(h[4]);}",[[]])
    for bit in range(14):
        test(f"""fn main() {{
           let a=zeros(33); for i in range(32) {{a[i]=v14(i);}}
           let b=a;for i in range(33) {{b[i]=a[i]^{1<<bit}; print(a[i]);}}
           assert(zinvalid(a)==33);print(dot(a,b));
           for i in range(33) {{a[i]=b[i]^{1<<bit}; print(a[i]);}}
           assert(zinvalid(a)==1);
        }}""",[[]])
print(HITS,'cross-backend cases passed')
