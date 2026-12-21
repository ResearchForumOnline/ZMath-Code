"""Screen algebraic regroupings in emitted C, before any compiler change."""
def plans(x,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags
    q=dict(entry=(x,[2,5]))
    m=x.index('/* Grouped mask spans. Complete')
    a,b=x[:m],x[m:]
    assert b.count('r65=r55>>shift(r64);')==2
    for name,expr in [('carry','(r29^r51)>>63'),('fold','((r29^r22)^r2)>>63'),('separate','((r29^r22)>>63)^(r2>>63)')]:
        for w in ([1,2,3] if arm else [2,4,6]):
            c=b.replace('r65=r55>>shift(r64);','r65='+expr+';',1)
            directive='unroll(disable)' if w==1 else f'unroll_count({w})'
            c=c.replace('unroll_count(3)' if arm else 'unroll_count(4)',directive,1)
            q[name+str(w)]=(a+c,[5])
    if arm:
        a=x.index('    uint32x4_t partial[16]')
        b=x.index('    for(;i+16<=n;i+=16) {',a)
        for n,k in [(16,4),(16,8),(24,6),(12,6),(8,4)]:
            c=x[a:b].replace('partial[16]',f'partial[{k}]').replace('256',str(n*16)).replace('j<16;j++){','j<'+str(n)+';j++){').replace('j<16;j++)s=', 'j<'+str(k)+';j++)s=').replace('partial[j]=vdotq_u32(partial[j]',f'partial[j%{k}]=vdotq_u32(partial[j%{k}]')
            assert f'j<{n};j++){{' in c and f'j<{k};j++)s=' in c and f'partial[{k}]' in c
            q[f'group{n}_{k}']=x[:a]+c+x[b:],[2]
    elif wide:
        a=x.index('        __m512i sums[4]={0};',x.index('static ZM_WALK I zm_sad8_walk'))
        b=x.index('    for(;i+64<=n;i+=64)',a)
        for n,k in [(8,2),(8,4),(12,3),(12,4),(16,4),(16,8),(24,6)]:
            c=f"""        __m512i sums[{k}]={{0}};
#pragma clang loop unroll(disable)
        for(;i+{n*64}<=n;i+={n*64}){{
#pragma clang loop unroll(full)
            for(int j=0;j<{n};j++){{
                __m512i x=_mm512_load_si512(left+i+64*j);
                __m512i y=_mm512_loadu_si512(right+i+64*j);
                sums[j%{k}]=_mm512_add_epi32(sums[j%{k}],_mm512_sad_epu8(x,y));
            }}
        }}
        for(int j=0;j<{k};j++)s=_mm512_add_epi32(s,sums[j]);
    }}
"""
            q[f'group{n}_{k}']=x[:a]+c+x[b:],[2]
    else:
        a=x.index('      __m256i lanes[4]={0};'.strip(),x.index('static ZM_WALK I zm_sad8_walk'))
        b=x.index('      __m256i s='.strip(),a)
        for n in (2,3,4):
            c=x[a:b].replace('_mm256_add_epi64','_mm256_add_epi32').replace('for(;i+128<=n;i+=128)',f'\n#pragma clang loop unroll_count({n})\n        for(;i+128<=n;i+=128)')
            q[f'dual{n}']=x[:a]+c+x[b:],[2]
    return q
