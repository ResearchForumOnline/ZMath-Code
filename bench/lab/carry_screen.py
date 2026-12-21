"""Unscored carry and dot-product schedules. Compare the same compiler inputs."""
from abi_mask import pack
from mirror_variants import scan

def mirror(x,mode):
    # Only the temporary diagnostic copy of previously emitted code is
    # varied. These register numbers belong to this particular compiled file.
    # Compiler work requires deriving the identities from data flow.
    if mode==0:return x
    def change(x,old,new):
        assert x.count(old)==2,old
        return x.replace(old,new,1)
    if mode==1:
        return change(x,'r65=r55>>shift(r64);','r65=(r22^r29^r2)>>63;')
    if mode==2:
        x=change(x,'r53=r51>>shift(r52);','r53=(r22>>63)^(r2>>63);')
        return change(x,'r65=r55>>shift(r64);','r65=((r22^r29)>>63)^(r2>>63);')
    if mode==3:
        x=change(x,'r54=r29^r53;','r54=(r29^(r22>>63))^r2;')
        return change(x,'r65=r55>>shift(r64);','r65=((r22^r29)>>63)^r2;')
    if mode==4:
        # Apply the carried sign only to the masked counts.
        x=change(x,'r57=r37&r56;','r57=(r37&~r22)^(r37&r2);')
        x=change(x,'r60=r49&r59;','r60=(r49&~(r29^(r22>>63)))^(r49&r2);')
        return change(x,'r65=r55>>shift(r64);','r65=((r22^r29)>>63)^r2;')
def matrix(x,ways):
    # Broadcast signed elements of a row from one pre-biased register.
    first=x.index('        __m512i even=bias,odd=')
    last=x.index('        total=_mm512_add_epi64(total,_mm512_mul_epu32(t,t));',first)
    return x[:first]+f'''        const __m512i signedrow=_mm512_xor_si512(_mm512_loadu_si512(x+64*i),_mm512_set1_epi8(-128));
        __m512i acc[{ways}]={{bias}};
#pragma clang loop unroll(full)
        for(int j=0;j<8;j++){{
            __m512i left=_mm512_permutexvar_epi64(_mm512_set1_epi64(j),signedrow);
            acc[j%{ways}]=_mm512_dpbusd_epi32(acc[j%{ways}],b[j],left);
        }}
        __m512i t=acc[0];
        for(int j=1;j<{ways};j++)t=_mm512_add_epi32(t,acc[j]);
        t=_mm512_add_epi32(t,_mm512_srli_epi64(t,32));
'''+x[last:]
def bits(x,n):
    i=x.index('    uint32x4_t lanes[16]={0};',x.index('static ZM_WALK I zm_bits8_walk'))
    j=x.index('#else',i)
    return x[:i]+f'''    uint32x4_t lanes[4]={{0}};
#pragma clang loop unroll(disable)
    for(;i+{n*64}<=n;i+={n*64}){{
#pragma clang loop unroll(full)
        for(int j=0;j<4;j++){{
            uint8x16_t w=vcntq_u8(vld1q_u8(input+i+16*j));
#pragma clang loop unroll(full)
            for(int h=1;h<{n};h++)w=vaddq_u8(w,vcntq_u8(vld1q_u8(input+i+16*j+64*h)));
            lanes[j]=vdotq_u32(lanes[j],w,vdupq_n_u8(1));
        }}
    }}
    for(int j=0;j<4;j++)sum=vaddq_u32(sum,lanes[j]);
'''+x[j:]
def plans(x,flags):
    out={'entry':(x,[1,2,3,4,5])}
    apple='__ARM_FEATURE_DOTPROD ' in flags
    for m in [1,2,3,4]:
        for n in [1,2,5]:
            out[f'carry{m}_{n}']=(scan(mirror(x,m),n),[5])
    if apple:
        for m in [0,2,3]:
            for n in [1,2]:
                out[f'dcarry{m}_{n}']=(scan(mirror(pack(x,'dot'),m),n),[5])
        for n in (2,3,4,6):
            out[f'count{n}']=(bits(x,n),[3])
    if '__AVX512VNNI__ ' in flags:
        for n in [1,2,4]:
            out[f'row{n}']=(matrix(x,n),[1])
    return out
