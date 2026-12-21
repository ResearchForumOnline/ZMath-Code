export interface Options {
  action?:'run'|'check'|'translate';
  language?:'zm'|'py'|'js'|'ts'|'c'|'cpp';
  entry?:string;
  executable?:string;
}
export interface Result {ok:true; output:string; value:number|string|null; type?:string; steps?:number; source?:string; functions?:string[]}
export function zmath(source:string,args?:(number|number[]|Int32Array|Uint16Array)[],options?:Options):Result;
