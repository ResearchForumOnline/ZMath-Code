"""Give the comparison programs the same 16-bit storage and eight-lane recurrence."""
from compare import *
k,m=48271,2147483647
coeff=[pow(k,j,m) for j in range(1,9)]
c=Path('task.c').read_text()
old='for(int i=0;i<n;i++){seed=seed*48271%2147483647;a[i]=W[seed%32];}'
assert old in c
parallel='int i=0;\nfor(;i+8<=n;i+=8){uint64_t base=(uint64_t)seed;\n'
for j,x in enumerate(coeff):
    parallel+=f'uint64_t t{j}=base*{x}ULL%2147483647ULL; a[i+{j}]=W[t{j}%32];\n'
parallel+='seed=(I)t7;\n}\n'+old.replace('int i=0','')
c=c.replace(old,parallel).replace('static int a[','static uint16_t a[').replace('static int rev[','static int8_t rev[')
Path('wide.c').write_text(c)
rs=Path('task.rs').read_text()
old='for _ in 0..n{seed=seed*48271%2147483647;a.push(W[seed%32]);}'
assert old in rs
parallel='for _ in 0..n/8{let base=seed;\n'
for j,x in enumerate(coeff):
    parallel+=f'let t{j}=base*{x}%2147483647; a.push(W[t{j}%32] as u16);\n'
parallel+='seed=t7;\n}\n'+old.replace('0..n','0..n%8').replace('W[seed%32]','W[seed%32] as u16')
rs=rs.replace(old,parallel).replace('rev[w]','rev[w as usize]')
Path('wide.rs').write_text(rs)
build([zig,'cc','-O3','-std=c17','wide.c','-o','wide-c'+ext])
build([zig,'cc','-O3','-x','c++','-std=c++17','-nostdlib++','wide.c','-o','wide-cpp'+ext])
build([rust,'--edition=2021','-C','opt-level=3','-C','target-cpu=native','wide.rs','-o','wide-rs'+ext])
