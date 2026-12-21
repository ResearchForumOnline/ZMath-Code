"""Unscored, pinned R32. Test bounded look-ahead and code footprint."""
def plans(x,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags
    q=dict(entry=(x,[2,4,5]))
    if not arm:
        a=x.index('static ZM_WALK I zm_sad8_walk')
        b=x.index('        for(;i+768<=n;i+=768){' if wide else '    for(;i+128<=n;i+=128){',a)
        c=x.index('\n',b)
        step=768 if wide else 128
        for d in ([768,1536,3072] if wide else [256,512,1024,2048]):
            for streams in ['both','right']:
                calls=''.join(f'                __builtin_prefetch({p}+i+{d},0,3);\n' for p in (['left','right'] if streams=='both' else ['right']))
                s=x[:c]+f'\n            if(i+{d}<n){{\n'+calls+'            }'+x[c:]
                q[f'look{streams}{d}']=s,[2]
        if not wide:
            for n in [1,2,3,4,6,8]:
                for align in ['left','right']:
                    a=x.index('    __m256i lanes[4]={0};',x.index('static ZM_WALK I zm_sad8_walk'))
                    z=x.index('    ZM_CLEANUP',b)
                    y=x[a:b].replace('(uintptr_t)(left)',f'(uintptr_t)({align})')
                    y+=f'''#pragma clang loop unroll(disable)
    for(;i+{n*32}<=n;i+={n*32}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{n};j++){{
            __m256i x=_mm256_loadu_si256((const __m256i*)(left+i+32*j));
            __m256i y=_mm256_loadu_si256((const __m256i*)(right+i+32*j));
            lanes[j%2]=_mm256_add_epi64(lanes[j%2],_mm256_sad_epu8(x,y));
        }}
    }}
    __m256i s=_mm256_add_epi64(lanes[0],lanes[1]);
'''
                    q[f'roll{align}{n}']=x[:a]+y+x[z:],[2]
    if arm:
        a=x.index('    uint32x4_t partial[16]')
        b=x.index('    for(;i+16<=n;i+=16) {',a)
        for d in [256,512,1024]:
            z=x[a:b].replace('for(int j=0;j<16;j++){',f'if(i+{d}<n){{__builtin_prefetch(left+i+{d},0,3);__builtin_prefetch(right+i+{d},0,3);}}\n        for(int j=0;j<16;j++){{')
            q[f'lookboth{d}']=x[:a]+z+x[b:],[2]
    for align in [16,32,64]:
        y=x.replace('#define ZM_OUTLINE __attribute__((noinline))','#define ZM_OUTLINE __attribute__((noinline,aligned('+str(align)+')))')
        assert y!=x
        q['boundary'+str(align)]=y,[2,4,5]
    for n in ([1,2,3,6] if arm else [1,2,3,4]):
        a=(x.rindex if arm else x.index)('static ZM_SHORT U zm_filter5(')
        b=x.index('#pragma clang loop unroll_count(',a)
        c=x.index('\n',b)
        q['width'+str(n)]=x[:b]+'#pragma clang loop '+('unroll(disable)' if n==1 else 'unroll_count('+str(n)+')')+x[c:],[4]
    return q
