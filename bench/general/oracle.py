"""Answers are computed outside the measured programs."""
from fixtures import OUT
import numpy as np

class Answers:
    def __init__(self):
        self.raw=np.fromfile(OUT/'samples.bin',np.uint8)
        q=np.fromfile(OUT/'quoted.csv',np.uint8)
        def prefix(x):
            return np.concatenate(([0],np.cumsum(x,dtype=np.int64)))
        self.bit=prefix(np.unpackbits(self.raw).reshape(-1,8).sum(axis=1))
        self.fourth=prefix(abs(np.diff(self.raw.astype(np.int32),n=4)))
        outside=np.cumsum(q==34)%2==0
        assert outside[255::256].all()
        self.delims=prefix(outside & ((q==44)|(q==10)))
    def answer(self,t,n,seed):
        align=256 if t==5 else 1
        off=(seed*104729%((len(self.raw)-n)//align+1))*align
        v=self.raw[off:off+n]
        if t==1:
            x=v[:n//1024*1024].astype(np.int32).reshape(-1,16,64)
            prod=x[:,:8]@x[:,8:].transpose(0,2,1)
            return int(np.square(prod,dtype=np.int64).sum())
        if t==2:
            h=n//2
            return int(abs(v[:h].astype(np.int16)-v[h:h+h]).sum())
        if t==4 and n<5:return 0
        prefix={3:self.bit,4:self.fourth,5:self.delims}[t]
        return int(prefix[off+n-(4 if t==4 else 0)]-prefix[off])
