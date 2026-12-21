// The runner emits the JavaScript source by removing type declarations.
declare const process: {argv:string[]};
declare function require(path:string):number[];
const W=require('./v14.js');
function run(task:number,n:number,seed:number):number{
    const rev=new Int16Array(16384).fill(-1);
    W.forEach((w,i)=>rev[w]=i);
    const a=new Uint16Array(n);
    for(let i=0;i<n;i++){seed=seed*48271%2147483647;a[i]=W[seed%32];}
    let s=0;
    if(task===4){for(let i=0;i<n;i+=17)a[i]^=4;for(const w of a)s+=Number(rev[w]<0);return s;}
    if(task===5){for(const w of a){const x=(rev[w]^16)-16;s+=x*x;}return s;}
    if(task===6){for(let i=0;i<n;i++)s+=i*i;return s;}
    let hist=new Int32Array(32);
    for(const w of a)hist[rev[w]]++;
    if(task===2){for(let i=0;i<16;i++)s+=hist[i]*hist[31-i];return s;}
    let ones=new Int32Array(14);
    for(let i=0;i<32;i++)for(let j=0;j<14;j++)ones[j]+=((W[i]>>j)&1)*hist[i];
    if(task===1){for(const x of ones)s+=x*(n-x);return s;}
    let cost=Infinity,best=0;
    for(let i=0;i<32;i++){let x=0;for(let j=0;j<14;j++)x+=((W[i]>>j)&1)?n-ones[j]:ones[j];if(x<cost){best=i;cost=x;}}
    return best;
}
console.log(run(+process.argv[2],+process.argv[3],+process.argv[4]));
