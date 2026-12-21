#![no_std]
use core::{ptr::read_unaligned, slice::from_raw_parts};
#[cfg(target_arch = "x86_64")] use core::arch::x86_64::*;
#[cfg(target_arch = "aarch64")] use core::arch::aarch64::*;

#[inline(always)]
unsafe fn dot(a:*const u8,b:*const u8)->u64 {
    #[cfg(target_feature="avx2")] {
        let mut s=_mm256_setzero_si256();
        for i in 0..4 {
            let x=_mm256_cvtepu8_epi16(_mm_loadu_si128(a.add(16*i).cast()));
            let y=_mm256_cvtepu8_epi16(_mm_loadu_si128(b.add(16*i).cast()));
            s=_mm256_add_epi32(s,_mm256_madd_epi16(x,y));
        }
        let v:[u32;8]=core::mem::transmute(s);
        v.iter().sum::<u32>() as u64
    }
    #[cfg(target_arch="aarch64")] {
        let mut s=vdupq_n_u32(0);
        for i in 0..4 {
            let x=vld1q_u8(a.add(16*i));
            let y=vld1q_u8(b.add(16*i));
            #[cfg(target_feature="dotprod")]
            {
                // Native unsigned dot on stable Rust, including Apple Silicon.
                core::arch::asm!("udot {s:v}.4s, {x:v}.16b, {y:v}.16b",
                    s=inout(vreg) s,x=in(vreg) x,y=in(vreg) y,
                    options(nomem,nostack,pure));
            }
            #[cfg(not(target_feature="dotprod"))]
            {
                s=vpadalq_u16(s,vmull_u8(vget_low_u8(x),vget_low_u8(y)));
                s=vpadalq_u16(s,vmull_high_u8(x,y));
            }
        }
        vaddvq_u32(s) as u64
    }
    #[cfg(not(any(target_arch="aarch64",target_feature="avx2")))]
    { (0..64).map(|i| (*a.add(i) as u32)*(*b.add(i) as u32)).sum::<u32>() as u64 }
}
#[inline(always)]
unsafe fn mask(p:*const u8,c:u8)->u64{
    #[cfg(target_feature="avx2")] {
        let v=_mm256_set1_epi8(c as i8);
        let lo=_mm256_loadu_si256(p.cast());
        let hi=_mm256_loadu_si256(p.add(32).cast());
        let a=_mm256_movemask_epi8(_mm256_cmpeq_epi8(lo,v)) as u32;
        let b=_mm256_movemask_epi8(_mm256_cmpeq_epi8(hi,v)) as u32;
        (a as u64) | ((b as u64)<<32)
    }
    #[cfg(target_arch="aarch64")] {
        let weights=[1u8,2,4,8,16,32,64,128,1,2,4,8,16,32,64,128];
        let w=vld1q_u8(weights.as_ptr());
        let mut x=[vdupq_n_u8(0);4];
        for i in 0..4 {x[i]=vandq_u8(w,vceqq_u8(vld1q_u8(p.add(i*16)),vdupq_n_u8(c)));}
        let pair=vpaddq_u8(vpaddq_u8(x[0],x[1]),vpaddq_u8(x[2],x[3]));
        vget_lane_u64::<0>(vreinterpret_u64_u8(vpadd_u8(vget_low_u8(pair),vget_high_u8(pair))))
    }
    #[cfg(not(any(target_arch="aarch64",target_feature="avx2")))]
    { (0..64).fold(0,|m,i|m|(((*p.add(i)==c)as u64)<<i)) }
}
#[inline(always)]
unsafe fn parity(x:u64)->u64{
    #[cfg(target_feature="pclmulqdq")]
    { _mm_cvtsi128_si64(_mm_clmulepi64_si128::<0>(_mm_cvtsi64_si128(x as i64),_mm_set1_epi64x(-1))) as u64 }
    #[cfg(not(target_feature="pclmulqdq"))]
    { let mut t=x;for s in [1,2,4,8,16,32]{t^=t<<s;} t }
}

// The shared driver supplies a valid non-null span no larger than 550000.
#[no_mangle]
pub unsafe extern "C" fn zmath_bytes(p:*const u8,n:usize,task:i64)->i64{
    let a=from_raw_parts(p,n);
    let mut sum=0u64;
    match task {
        1 => for tile in a.chunks_exact(1024){
            let b=tile.as_ptr();
            for i in 0..8 {for j in 8..16 {
                let x=dot(b.add(i*64),b.add(j*64)); sum+=x*x;
            }}
        },
        2 => {
            let h=n/2;
            let mut i=0;
            #[cfg(target_feature="avx2")] {
                let mut s=_mm256_setzero_si256();
                while i+32<=h {
                    s=_mm256_add_epi64(s,_mm256_sad_epu8(_mm256_loadu_si256(p.add(i).cast()),
                        _mm256_loadu_si256(p.add(h+i).cast())));
                    i+=32;
                }
                let x:[u64;4]=core::mem::transmute(s);
                sum=x.iter().sum();
            }
            #[cfg(target_arch="aarch64")] {
                let mut s=vdupq_n_u32(0);
                while i+16<=h {
                    s=vpadalq_u16(s,vpaddlq_u8(vabdq_u8(vld1q_u8(p.add(i)),vld1q_u8(p.add(h+i)))));
                    i+=16;
                }
                sum=vaddvq_u32(s) as u64;
            }
            // i <= h and 2*h <= n. The scalar tail has equal lengths.
            while i<h {sum+=(*p.add(i)).abs_diff(*p.add(h+i)) as u64;i+=1;}
        },
        3 => {
            let mut words=a.chunks_exact(8);
            for w in &mut words {sum+=read_unaligned(w.as_ptr().cast::<u64>()).count_ones() as u64;}
            for v in words.remainder(){sum+=v.count_ones() as u64;}
        },
        4 => {
            sum=a.windows(5).map(|w|{
                let x=w[0] as i16+w[4] as i16+6*w[2] as i16-4*(w[1] as i16+w[3] as i16);
                x.unsigned_abs() as u32
            }).sum::<u32>() as u64;
        },
        _ => {
            let mut chunks=a.chunks_exact(64);
            let mut state=0u64;
            for row in &mut chunks {
                let b=row.as_ptr();
                let inside=parity(mask(b,34))^state;
                sum+=((mask(b,44)|mask(b,10))&!inside).count_ones() as u64;
                state=0u64.wrapping_sub(inside>>63);
            }
            let mut inside=state!=0;
            for &b in chunks.remainder(){
                inside^=b==34;
                sum+=(!inside & ((b==44)|(b==10))) as u64;
            }
        }
    }
    sum as i64
}
