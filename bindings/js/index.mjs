// Node host for ZJavaScript and ZTypeScript. No dependency install.
import {spawnSync} from "node:child_process";

export function zmath(source, args=[], options={}) {
  const env={...process.env};
  delete env.OPENAI_API_KEY;
  const values=args.map(x=>ArrayBuffer.isView(x)?Array.from(x):x);
  const scalars=values.filter(x=>!Array.isArray(x));
  const vectors=values.filter(Array.isArray);
  if(!scalars.every(x=>Number.isFinite(x)&&(!Number.isInteger(x)||Number.isSafeInteger(x)))||
     !vectors.every(v=>v.every(Number.isSafeInteger))) throw RangeError("Expected finite numbers and safe integer vectors");
  const input=JSON.stringify({source, args:scalars, vectors,
    action:options.action||'run', language:options.language||'zm', entry:options.entry||'main'})+"\n";
  if(Buffer.byteLength(input)>2097152) throw RangeError("Split the input into smaller batches");
  const proc=spawnSync(options.executable||env.ZMATH||'zmath',['bridge'],
    {env,input,encoding:'utf8',maxBuffer:8388608,timeout:30000,windowsHide:true});
  if(proc.error) throw proc.error;
  if(proc.status!==0) throw Error(proc.stderr||"Bridge failed");
  const r=JSON.parse(proc.stdout);
  if(!r.ok) throw Error(r.error);
  if(r.type==='i64'&&!Number.isSafeInteger(r.value)) throw RangeError("Result exceeds safe integer range. Use Python for an exact result.");
  return r;
}
