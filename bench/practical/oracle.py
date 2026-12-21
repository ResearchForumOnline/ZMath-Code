"""Independent reference calculations. No imports into any timed program."""
from fixtures import OUT
from bisect import bisect_left
from itertools import accumulate
import numpy as np

class Answers:
    def __init__(self):
        self.pages=(OUT/'pages.bin').read_bytes()
        rows=(OUT/'clock.csv').read_bytes().splitlines(keepends=True)
        self.ends=list(accumulate(len(r) for r in rows))
        self.sums=list(accumulate((int(r.split(b',')[0])*int(r.split(b',')[1]) for r in rows[1:]),initial=0))
        pix=np.fromfile(OUT/'blue.bin',np.uint8).reshape(-1,1200).astype(np.int32)
        dx=pix[:,2:]-pix[:,:-2]
        dy=pix[2:]-pix[:-2]
        self.edges=(abs(dx[:-2]+2*dx[1:-1]+dx[2:])+abs(dy[:,:-2]+2*dy[:,1:-1]+dy[:,2:])).sum(axis=1)
        self.old=np.fromfile(OUT/'v1.bin',np.uint8)
        self.new=np.fromfile(OUT/'v2.bin',np.uint8)
        p=np.fromfile(OUT/'watts.bin','<u2')
        # Each sum fits in int32. No sentinel substitution in this oracle.
        sums=np.convolve(p.astype(np.int32),np.ones(15,dtype=np.int32),'valid')
        missing=np.convolve((p==65535).astype(np.int8),np.ones(15,dtype=np.int8),'valid')
        self.peaks=np.where(missing,-1,sums)
        self.sizes=[0,len(self.pages),self.ends[-1],pix.size,self.old.size,p.nbytes]

    def answer(self,t,n,seed,with_offset=False):
        stride={3:1200,5:2}.get(t,1)
        off=seed*104729%((self.sizes[t]-(n//2 if t==4 else n))//stride+1)*stride
        if t==1:
            value=self.pages.count(b'href="',off,off+n)
        elif t==2:
            a=bisect_left(self.ends,off+1)
            b=bisect_left(self.ends,off+n+1)-1
            value=self.sums[b]-self.sums[a] if b>a else 0
        elif t==3:
            a=off//1200
            value=self.edges[a:a+max(0,n//1200-2)].sum()
        elif t==4:
            d=self.old[off:off+n//2]!=self.new[off:off+n//2]
            runs=np.count_nonzero(np.diff(d,prepend=False,append=False))//2
            value=np.count_nonzero(d)+8*runs
        elif t==5:
            a=off//2
            value=self.peaks[a:a+max(0,n//2-14)].max(initial=-1)
        else: raise ValueError(t)
        return (off,int(value)) if with_offset else int(value)
