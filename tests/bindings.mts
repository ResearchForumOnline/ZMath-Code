import {zmath, type Result} from '../bindings/js/index.mjs';
const r: Result=zmath('fn main(a:vec, b:vec) -> i64 {return dot(a,b);}',[[2,4],[3,5]]);
if (r.value !== 26) throw new Error('unexpected answer');
const w: Result=zmath('fn main() -> z5 {return pair("-0","0");}');
if (w.word?.payload !== 1 || w.word.raw14 !== 0b01110001011001 || w.word.indices[1] !== 2 || w.word.symbols[0] !== "−0") throw new Error('unexpected V14 coordinates');
if (!zmath('orient 0 -0; unorient 0 --0; probs', [], {language:'zq'}).output.includes('1   1')) throw new Error('direction gate');
console.log('TypeScript host OK');
