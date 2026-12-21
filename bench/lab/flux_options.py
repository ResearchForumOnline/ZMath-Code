"""Algebraic carry scans and sliding filter windows. Diagnostic only."""
def plans(x,flags):
    arm='__ARM_FEATURE_DOTPROD ' in flags
    wide='__AVX512BW__ ' in flags
    q=dict(entry=(x,[4,5]))
    at=x.index('/* Grouped mask spans. Complete')
    top,b=x[:at],x[at:]
    assert 'r54=r29^r53;' in b and 'r65=r55>>shift(r64);' in b
    for tag,mid,carry in [
        ('prefix','(r29^(r22>>63))^r2','((r29^r22)>>63)^r2'),
        ('high','(r29^(r22>>63))^(r2>>63)','((r29^r22)>>63)^(r2>>63)'),
        ('delayed','(r29^(r22>>63))^(running>>63)','(running^=(r29^r22))>>63'),
        ('direct','r29^r53','((r29^r22)>>63)^r2')]:
        for w in ([2,3] if arm else [2,4]):
            c=b.replace('r54=r29^r53;',f'r54={mid};',1).replace('r65=r55>>shift(r64);',f'r65={carry};',1)
            c=c.replace('unroll_count(3)' if arm else 'unroll_count(4)',f'unroll_count({w})',1)
            if tag=='delayed':
                c=c.replace('I chunks=', 'I running=r2;\n    I chunks=',1).replace('r50=r22^r2;','r50=r22^(running>>63);',1)
            q[tag+str(w)]=top+c,[5]
    a=(x.rindex if arm else x.index)('static ZM_SHORT U zm_filter5(')
    z=x.index('    /* At most',a)
    if arm:
        i=x.index('        uint8x16_t a=vld1q_u8(s)',a)
        j=x.index('        uint16x8_t x=',i)
        for stride in [1,2,3,4,6,8]:
            piece=x[a:i].replace('#ifdef __clang__','uint8x16_t ahead=blocks?vld1q_u8(p):vdupq_n_u8(0);\n#ifdef __clang__').replace('unroll_count(4)',f'unroll_count({stride})')
            piece+='''        uint8x16_t a=ahead;
        if(j+1<blocks)ahead=vld1q_u8(s+16);
        else {uint32_t tail; memcpy(&tail,s+16,4); ahead=vreinterpretq_u8_u32(vdupq_n_u32(tail));}
        uint8x16_t b=vextq_u8(a,ahead,1),c=vextq_u8(a,ahead,2),d=vextq_u8(a,ahead,3),e=vextq_u8(a,ahead,4);
'''
            q[f'carry{stride}']=x[:a]+piece+x[j:],[4]
            # rolling pair differences with widening, no coefficient restriction beyond k,m bounds
            raw=x[a:z].replace('unroll_count(4)',f'unroll_count({stride})')
            start=raw.index('        uint16x8_t l=')
            end=raw.index('    }',start)
            alt=raw[:start]+'''        uint8x8_t coeff=vdup_n_u8((uint8_t)k);
        x=vmlsl_u8(vmlsl_u8(x,vget_low_u8(b),coeff),vget_low_u8(d),coeff);
        y=vmlsl_u8(vmlsl_u8(y,vget_high_u8(b),coeff),vget_high_u8(d),coeff);
        sum=vpadalq_u16(sum,vreinterpretq_u16_s16(vaddq_s16(vabsq_s16(vreinterpretq_s16_u16(x)),vabsq_s16(vreinterpretq_s16_u16(y)))));
'''+raw[end:]
            q[f'residual{stride}']=x[:a]+alt+x[z:],[4]
    else:
        i=x.index('        zm_fblock first,bc,de,last;',a)
        j=x.index('        sum=ZF(add_epi32)',i)
        for stride in [1,2,3,4,6,8,12,16]:
            piece=x[a:i].replace('unroll_count(8)',f'unroll_count({stride})')
            piece+='''        zm_fblock ab,cd,ef;
        memcpy(&ab,s,ZM_FILTER);memcpy(&cd,s+2,ZM_FILTER);memcpy(&ef,s+4,ZM_FILTER);
        zm_fblock u=ZF(add_epi16)(ZF(maddubs_epi16)(ab,a),ZF(maddubs_epi16)(cd,b));
        zm_fblock v=ZF(add_epi16)(ZF(maddubs_epi16)(cd,c),ZF(maddubs_epi16)(ef,d));
#if defined(__AVX512BW__)
        ef=_mm512_and_si512(ef,ZF(set1_epi16)(255));
#else
        ef=_mm256_and_si256(ef,ZF(set1_epi16)(255));
#endif
        zm_fblock even=ZF(abs_epi16)(ZF(add_epi16)(u,ef));
        zm_fblock odd=ZF(abs_epi16)(ZF(add_epi16)(v,ZF(srli_epi16)(ab,8)));
'''
            q[f'pairs{stride}']=x[:a]+piece+x[j:],[4]
    return q
