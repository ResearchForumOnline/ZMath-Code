import {zmath, type Result} from '../bindings/js/index.mjs';
const r: Result=zmath('fn main(a:vec, b:vec) -> i64 {return dot(a,b);}',[[2,4],[3,5]]);
if (r.value !== 26) throw new Error('unexpected answer');
console.log('TypeScript host OK');
