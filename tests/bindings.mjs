import {zmath} from '../bindings/js/index.mjs';
import assert from 'node:assert/strict';
assert.equal(zmath('fn main(a:vec, b:vec) -> i64 {return dot(a,b);}',[[1,2],new Int32Array([7,9])]).value,25);
assert.equal(zmath('function main(x:number):number {return x*x;}',[2.5],{language:'ts'}).value,6.25);
assert.equal(zmath('fn main(a:z5) -> i64 {return value5(~a);}',[5]).value,26);
assert.throws(()=>zmath('fn main() { print(8/0); }'),/zero/);
assert.throws(()=>zmath('fn main() -> i64 { return 9007199254740993; }'),/safe/);
console.log('JavaScript host OK');
