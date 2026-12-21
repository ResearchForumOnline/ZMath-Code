"""Synthetic-only lane schedules. Fit no parameters to official inputs."""
def near(s,w,mode):
    pivot=s.index('/* Grouped mask spans. Complete')
    a,b=s[:pivot],s[pivot:]
    b=b.replace('unroll_count(3)','unroll_count(%d)'%w,1)
    if mode==0:return a+b
    old='r62=(I)((U)r58+(U)r61);'
    assert old in b
    if mode==1:
        expr='vaddlvq_u8(vcntq_u8(vreinterpretq_u8_u64(vcombine_u64(vcreate_u64((U)r57),vcreate_u64((U)r60)))))'
    elif mode==2:
        expr='vaddvq_u8(vcntq_u8(vreinterpretq_u8_u64(vcombine_u64(vcreate_u64((U)r57),vcreate_u64((U)r60)))))'
    else:
        expr='vaddv_u8(vadd_u8(vcnt_u8(vcreate_u8((U)r57)),vcnt_u8(vcreate_u8((U)r60))))'
    return a+b.replace(old,'r62=(I)'+expr+';',1)
def filter16(s,w,k):
    i=s.index('    uint32x4_t sum=vdupq_n_u32(0);',s.index('#define ZM_FILTER 16'))
    b=s.index('#ifdef __clang__',i)
    j=s.index('        const uint8_t *s=p+j*16;',b)
    l=s.index('        sum=vpadalq_u16(sum',j)
    body=s[j:l].replace('p+j*16','p+(j+lane)*16')
    text=f'''    I j=0;
    if(k>=0 && k<=4 && m>=0 && m<=6){{
#ifdef __clang__
#pragma clang loop unroll(disable)
#endif
        for(;j+{w}<=blocks;j+={w}){{
            uint16x8_t columns[{k}]={{0}};
#ifdef __clang__
#pragma clang loop unroll(full)
#endif
            for(int lane=0;lane<{w};lane++){{
'''+''.join('        '+line+'\n' for line in body.splitlines())+f'''                uint16x8_t pair=vabaq_u16(vabdq_u16(x,l),y,h);
                columns[lane%{k}]=vaddq_u16(columns[lane%{k}],pair);
            }}
            uint16x8_t subtotal=columns[0];
            for(int column=1;column<{k};column++)subtotal=vaddq_u16(subtotal,columns[column]);
            sum=vpadalq_u16(sum,subtotal);
        }}
    }}
'''
    return s[:b]+text+s[b:].replace('for(I j=0;j<blocks;j++)','for(;j<blocks;j++)',1).replace('unroll_count(4)','unroll(disable)',1)
def carry(s,mode,width):
    i=s.index('    __m256i x=_mm256_xor_si256(*a,b);')
    l=s.index('    return carry;',i)
    a=['*a','b','c']
    for j in range(mode):a=a[1:]+[a[0]]
    x,y,z=a
    body=f'''    __m256i x=_mm256_xor_si256({x},{y});
    __m256i carry=_mm256_or_si256(_mm256_and_si256({x},{y}),_mm256_and_si256(x,{z}));
    *a=_mm256_xor_si256(x,{z});
'''
    p=s.index('        for(;i+1024<=n;i+=1024){',s.index('        __m256i one=sum,two=sum,four=sum,eight=sum;'))
    return s[:i]+body+s[l:p]+s[p:].replace('1024',str(width*512),2).replace('batch<2','batch<%d'%width,1)
def plans(s,flags):
    q={}
    if '__ARM_FEATURE_DOTPROD ' in flags:
        q['entry']=s,[4,5]
        for w in [1,2,3,4]:
            for v in range(4):
                if v==0 and w==3:continue
                q[f'combine{v}d{w}']=near(s,w,v),[5]
        for w in [4,8,12,16]:
            for v in [1,2,4]:
                q[f'rows{w}x{v}']=filter16(s,w,v),[4]
    elif '__AVX512VPOPCNTDQ__ ' not in flags and '__AVX2__ ' in flags:
        q['entry']=s,[3]
        for w in [1,2,3,4]:
            for v in range(3):
                if v==0 and w==2:continue
                q[f'tree{v}d{w}']=carry(s,v,w),[3]
    else:
        q['entry']=s,[3]
    return q
