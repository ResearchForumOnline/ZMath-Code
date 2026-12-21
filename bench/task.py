import sys
from v14 import W

def run(t,n,seed):
    rev = {w:i for i,w in enumerate(W)}
    a = []
    for _ in range(n):
        seed = seed*48271%2147483647
        a.append(W[seed%32])
    if t==4:
        for i in range(0,n,17):
            a[i] ^= 4
        return sum(w not in rev for w in a)
    if t==5:
        return sum(((rev[w]^16)-16)**2 for w in a)
    if t==6:
        return sum(i*i for i in range(n))
    hist=[0]*32
    for w in a:
        hist[rev[w]] += 1
    if t==2:
        return sum(hist[i]*hist[31-i] for i in range(16))
    ones=[sum(((w>>j)&1)*x for w,x in zip(W,hist)) for j in range(14)]
    if t==1:
        return sum(x*(n-x) for x in ones)
    return min(range(32),key=lambda i:sum(n-x if W[i]>>j&1 else x for j,x in enumerate(ones)))

if __name__=='__main__':
    print(run(*map(int,sys.argv[1:])))
