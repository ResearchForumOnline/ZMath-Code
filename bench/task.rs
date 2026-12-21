include!("v14.rs");
fn run(t:usize,n:usize,mut seed:usize)->i64{
    let mut rev=[-1i64;16384];
    for (i,&w) in W.iter().enumerate(){rev[w]=i as i64;}
    let mut a=Vec::with_capacity(n);
    for _ in 0..n{seed=seed*48271%2147483647;a.push(W[seed%32]);}
    if t==4{for w in a.iter_mut().step_by(17){*w^=4;}
        return a.iter().filter(|&&w|rev[w]<0).count() as i64;}
    if t==5{return a.iter().map(|&w|((rev[w]^16)-16).pow(2)).sum();}
    if t==6{return (0..n as i64).map(|i|i*i).sum();}
    let mut hist=[0i64;32];
    for w in a{hist[rev[w] as usize]+=1;}
    if t==2{return (0..16).map(|i|hist[i]*hist[31-i]).sum();}
    let mut ones=[0i64;14];
    for (j,x) in ones.iter_mut().enumerate(){
        for i in 0..32{*x+=((W[i]>>j)&1) as i64*hist[i];}
    }
    if t==1{return ones.iter().map(|&x|x*(n as i64-x)).sum();}
    (0..32).min_by_key(|&i|ones.iter().enumerate().map(|(j,&x)|if (W[i]>>j)&1==1{n as i64-x}else{x}).sum::<i64>()).unwrap() as i64
}
fn main(){
    let v:Vec<usize>=std::env::args().skip(1).map(|s|s.parse().unwrap()).collect();
    println!("{}",run(v[0],v[1],v[2]));
}
