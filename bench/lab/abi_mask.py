"""Unix mask formation, code placement and on-demand diagnostics."""
from unix_variants import layout,unix_stdio

def pack(src,mode):
    words='''#define ZM_EXPERIMENT 1
static inline U arm_pack(uint8x16_t *c){
'''
    if mode=='interleave':
        words+='''    uint8x16_t lo=vbslq_u8(vdupq_n_u8(0x11),c[0],c[1]);
    uint8x16_t hi=vbslq_u8(vdupq_n_u8(0x44),c[2],c[3]);
    uint8x16_t twin=vbslq_u8(vdupq_n_u8(0x33),lo,hi);
    return vget_lane_u64(vreinterpret_u64_u8(vshrn_n_u16(vreinterpretq_u16_u8(twin),4)),0);
}
'''
    elif mode=='dot':
        words+='''    const int8x16_t w={-1,-2,-4,-8,-16,-32,-64,-128,-1,-2,-4,-8,-16,-32,-64,-128};
    int32x4_t z[4];
    for(int j=0;j<4;j++)z[j]=vdotq_s32(vdupq_n_s32(0),vreinterpretq_s8_u8(c[j]),w);
    int16x8_t both=vmovn_high_s32(vmovn_s32(vpaddq_s32(z[0],z[1])),vpaddq_s32(z[2],z[3]));
    return vget_lane_u64(vreinterpret_u64_s8(vmovn_s16(both)),0);
}
'''
    else:
        words+='''    uint8x16_t m[4];
    const uint8x16_t weights={1,2,4,8,16,32,64,128,1,2,4,8,16,32,64,128};
    for(int j=0;j<4;j++)m[j]=vandq_u8(weights,c[j]);
    uint8x16_t t=vpaddq_u8(vpaddq_u8(m[0],m[1]),vpaddq_u8(m[2],m[3]));
    uint8x16_t compressed=vpaddq_u8(t,t);
    return vgetq_lane_u64(vreinterpretq_u64_u8(compressed),0);
}
'''
    a=src.index('static inline U zm_mask64(')
    b=src.index('\n',a)
    z=src.index('}\n#endif',b)
    load='''    uint8x16_t m[4];
    for(int j=0;j<4;j++){
        uint8x16_t other=diff?vld1q_u8(b+16*j):vdupq_n_u8(value);
        m[j]=vceqq_u8(vld1q_u8(a+16*j),other);
    }
    return arm_pack(m);
'''
    if mode=='interleave':
        load='''    uint8x16x4_t x=vld4q_u8(a),y;
    if(diff)y=vld4q_u8(b);
    uint8x16_t m[4];
    for(int j=0;j<4;j++)
        m[j]=vceqq_u8(x.val[j],diff?y.val[j]:vdupq_n_u8(value));
    return arm_pack(m);
'''
    src=src[:a]+words+src[a:b]+'\n'+load+src[z:]
    a=src.index('    const uint8x16_t weights=',src.index('static ZM_SHORT I zm_either'))
    b=src.index('    uint8x16_t m[4];',a)
    z=src.index('        m[j]=vandq_u8(weights,hit);',b)
    e=src.index('#else',z)
    body=src[b:z]
    if mode=='interleave':
        body='    uint8x16x4_t data=vld4q_u8(p);\n'+body.replace('vld1q_u8(p+16*j)','data.val[j]')
    return src[:a]+body+'''        m[j]=hit;
    }
    return (I)arm_pack(m);
'''+src[e:]

def scan(src,arm,n):
    a=src.index('/* Grouped mask spans. Complete')
    b=src.index('    for(I k=0;k<chunks;',a)
    control=src[a:b].replace('unroll_count(3)' if arm else 'unroll_count(4)',f'unroll_count({n})')
    return src[:a]+control+src[b:]

def entry(src,flavour):
    src=src.replace('__attribute__((minsize))\n#endif\nint64_t zmath_bytes',f'__attribute__(({flavour}))\n#endif\nint64_t zmath_bytes')
    return src

def plans(base,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    out={'base':(base,[1,2,3,4,5])}
    def add(name,src,tasks=[1,2,3,4,5]):
        assert src not in [s for s,t in out.values()],name
        out[name]=src,tasks
    for key,attrs in [('hot','hot'),('front','hot,minsize'),('noinline','noinline,hot')]:
        add(key,entry(base,attrs))
    hot=base.replace('static ZM_OUTLINE I zm_end','static __attribute__((hot,noinline)) I zm_end').replace('static ZM_WALK I zm_', 'static __attribute__((hot,noinline)) I zm_')
    add('coalesce',entry(hot,'minsize,hot'))
    # Keep the compact dispatcher and place streamed loops after it.
    add('narrow',layout(entry(base,'minsize,hot'),32))
    add('stdio',unix_stdio(entry(base,'minsize,hot')))
    if arm:
        for m in ['interleave','dot','short']:
            for n in (1,2,3,4):
                src=pack(base,m)
                add(m+str(n),src if n==3 else scan(src,arm,n),[5])
    else:
        from byte_sweep import prefetch,distance
        if '__AVX2__ ' in flags:
            if '__AVX512BW__ ' not in flags:
                for n in (1,2,4,8):
                    add('pair'+str(n),distance(base,n,32),[2])
                for offset in (256,512,1024,2048,4096):
                    for i,which in enumerate([['right'],['left','right']]):
                        add(f'look{offset}_{i}',prefetch(base,32,offset,which),[2])
            else:
                for n in (1,2,3,5,6,8):
                    add('groups'+str(n),scan(base,arm,n),[5])
    return out
FULL={'base','hot','front','coalesce','narrow','stdio'}
