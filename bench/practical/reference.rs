#![no_std]
use core::slice::from_raw_parts;
extern "C" { fn memchr(p:*const u8, c:i32, size:usize) -> *const u8; }

#[inline]
unsafe fn watts(p:*const u8) -> i32 {
    let x=u16::from_le((p as *const u16).read_unaligned());
    if x==65535 {-1000000} else {x as i32}
}

// SAFETY: the driver supplies n readable bytes. All pointer ranges stay in that slice.
#[no_mangle]
pub unsafe extern "C" fn zmath_bytes(a:*const u8, n:usize, t:i64) -> i64 {
    let mut total=0i64;
    let end=a.add(n);
    match t {
        1 => {
            let mut p=a;
            while end.offset_from(p)>=6 {
                p=memchr(p,104,end.offset_from(p) as usize-5);
                if p.is_null() {break}
                total+=(from_raw_parts(p,6)==b"href=\"") as i64;
                p=p.add(1);
            }
        }
        2 => {
            let mut p=memchr(a,10,n);
            while !p.is_null() && p.add(1)<end {
                p=p.add(1);
                let e=memchr(p,10,end.offset_from(p) as usize);
                if e.is_null() {break}
                let (mut x,mut y)=(0u32,0u32);
                while p<e && *p!=44 {x=x*10+*p as u32-48; p=p.add(1);}
                if p<e {p=p.add(1);}
                while p<e && *p!=44 {y=y*10+*p as u32-48; p=p.add(1);}
                total+=(x as i64)*(y as i64);
                p=e;
            }
        }
        3 => {
            const W:usize=1200;
            for y in 1..(n/W).saturating_sub(1) {
                let p=a.add(y*W);
                let u=p.sub(W);
                let d=p.add(W);
                for x in 1..W-1 {
                    let tl=*u.add(x-1) as i32;
                    let tr=*u.add(x+1) as i32;
                    let bl=*d.add(x-1) as i32;
                    let br=*d.add(x+1) as i32;
                    let gx=tr+br-tl-bl+2*(*p.add(x+1) as i32-*p.add(x-1) as i32);
                    let gy=bl+br-tl-tr+2*(*d.add(x) as i32-*u.add(x) as i32);
                    total+=(gx.abs()+gy.abs()) as i64;
                }
            }
        }
        4 => {
            let bytes=from_raw_parts(a,n);
            let (l,r)=bytes.split_at(n/2);
            let mut prev=false;
            for (x,y) in l.iter().zip(r) {
                let changed=x!=y;
                total+=changed as i64+8*(changed && !prev) as i64;
                prev=changed;
            }
        }
        _ => {
            if n<30 {return -1}
            let mut sum=0;
            let mut best=-1;
            for i in 0..14 {sum+=watts(a.add(2*i));}
            for i in 14..n/2 {
                sum+=watts(a.add(2*i));
                best=best.max(sum);
                sum-=watts(a.add(2*i-28));
            }
            return best as i64;
        }
    }
    total
}
