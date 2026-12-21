"""Millisecond medians and paired bootstrap intervals for predeclared native tests."""
import statistics as st,random,json,sys
from pathlib import Path
for path in sys.argv[1:]:
    rows=json.loads(Path(path).read_text())
    print(Path(path).name)
    for task in range(1,6):
        m=[r['ms'] for r in rows if r['task']==task]
        n=len(m)
        print(task,n,'ZMath',round(st.median(r['ZMath'] for r in m),3),end=' ')
        for name in ('C','C++','Rust'):
            rng=random.Random(2108+task)
            ratio=[r[name]/r['ZMath'] for r in m]
            boot=sorted(st.median(rng.choices(ratio,k=n)) for _ in range(5000))
            print(f"{name} {st.median(r[name] for r in m):.3f} {st.median(ratio):.3f} [{boot[124]:.3f},{boot[4874]:.3f}] {sum(r>1 for r in ratio)}",end=' ')
        print()
