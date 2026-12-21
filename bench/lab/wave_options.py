"""Measure bounded reductions and prefix forms. Changes to emitted code are lab-only."""
def plans(x,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    q=dict(entry=(x,[1,3] if arm else [2,5]))
    if arm:
        a=x.index('    uint32x4_t lanes[16]',x.index('static ZM_WALK I zm_bits8_walk'))
        b=x.index('#else',a)
        for count in [8,12,16,24]:
            for step in [2,4]:
                piece=f'''    uint32x4_t partial[{step}]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{count*16}<=n;i+={count*16}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{count};j++){{
            uint8x16_t counts=vcntq_u8(vld1q_u8(input+i+16*j));
            partial[j%{step}]=vdotq_u32(partial[j%{step}],counts,vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<{step};j++)sum=vaddq_u32(sum,partial[j]);
'''
                q[f'pop{count}by{step}']=x[:a]+piece+x[b:],[3]
        a=x.index('static ZM_SHORT U zm_i8mm_grid')
        for width in [1,4,8]:
            q['energy'+str(width)]=x[:a]+x[a:].replace('unroll_count(2)',f'unroll_count({width})',1),[1]
        q['fullgrid']=x[:a]+x[a:].replace('r+=4','r+=8',1).replace('acc[2][4]','acc[4][4]',1).replace('uint8x16_t b=zm_pairrows(x+64*r+k+128);','''uint8x16_t b=zm_pairrows(x+64*r+k+128);
            uint8x16_t d=zm_pairrows(x+64*r+k+256),e=zm_pairrows(x+64*r+k+384);''',1).replace('acc[1][j]=vmmlaq_u32(acc[1][j],b,c);','''acc[1][j]=vmmlaq_u32(acc[1][j],b,c);
                acc[2][j]=vmmlaq_u32(acc[2][j],d,c);
                acc[3][j]=vmmlaq_u32(acc[3][j],e,c);''',1).replace('for(int i=0;i<2;i++)for(int j=0;j<4;j++)','for(int i=0;i<4;i++)for(int j=0;j<4;j++)',1),[1]
        return q
    a=x.index('    __m256i lanes[4]={0};',x.index('static ZM_WALK I zm_sad8_walk'))
    b=x.index('    ZM_CLEANUP',a)
    for stride in [4,6,8,12]:
        for mode in ['both','back','flat']:
            move=32*stride
            piece=f'''    __m256i s=_mm256_setzero_si256();
    __m256i acc[2]={{0}};
'''
            if mode=='both':
                piece+=f'''    I end=n;
#pragma clang loop unroll(disable)
    for(;end-i>={2*move};i+={move}){{
        end-={move};
#pragma clang loop unroll(full)
        for(int j=0;j<{stride};j++){{
            __m256i x=_mm256_loadu_si256((const __m256i*)(left+i+j*32)),y=_mm256_loadu_si256((const __m256i*)(right+i+j*32));
            __m256i u=_mm256_loadu_si256((const __m256i*)(left+end+j*32)),v=_mm256_loadu_si256((const __m256i*)(right+end+j*32));
            acc[0]=_mm256_add_epi32(acc[0],_mm256_sad_epu8(x,y));
            acc[1]=_mm256_add_epi32(acc[1],_mm256_sad_epu8(u,v));
        }}
    }}
    /* Leave at least one full vector for the masked final read if necessary. */
    n=end;
'''
            else:
                off='n-i-'+str(move) if mode=='back' else 'i'
                piece+=f'''#pragma clang loop unroll(disable)
    for(;n-i>={move};i+={move}){{
#pragma clang loop unroll(full)
        for(int j=0;j<{stride};j++){{
            __m256i x=_mm256_loadu_si256((const __m256i*)(left+({off})+j*32)),y=_mm256_loadu_si256((const __m256i*)(right+({off})+j*32));
            acc[j%2]=_mm256_add_epi32(acc[j%2],_mm256_sad_epu8(x,y));
        }}
    }}
'''
                if mode=='back':piece+='    n-=i;i=0;\n'
            piece+='    s=_mm256_add_epi32(acc[0],acc[1]);\n'
            q[mode+str(stride)]=x[:a]+piece+x[b:],[2]
    for style in ['linear','invert','parity']:
        for w in [3,4,5]:
            a=x.index('/* Grouped mask spans. Complete')
            parts=x[a:].replace('unroll_count(4)',f'unroll_count({w})',1)
            if style=='parity':
                parts=parts.replace('r65=((r29^r22)>>63)^r2;', 'r65=-(zm_popcount(r20^r27)&1)^r2;',1)
            if style=='invert':
                parts=parts.replace('r54=(r29^(r22>>63))^r2;','r54=r29^r53;',1)
            y=x[:a]+parts
            if style=='linear':y=y.replace('if(a<128 && b<128 && ((a^b)&15)){','if(0){',1)
            q[style+str(w)]=y,[5]
    return q
