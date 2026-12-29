/* Quarta host. ZMath samples the section, twist, profile and station heights.
   The renderer and both exporters share one closed triangle mesh in millimetres. */
;(function () {
  'use strict'
  const zm = globalThis.ZMath_quarta.zmathNumber
  const tau = Math.PI * 2
  const presets = [
    {style:0, height:168, diameter:126, depth:24, ribs:24, twist:108, wall10:32},
    {style:1, height:148, diameter:144, depth:20, ribs:16, twist:-86, wall10:38},
    {style:2, height:204, diameter:110, depth:18, ribs:32, twist:138, wall10:30}
  ].map(x=>Object.freeze(x))
  const limits = {style:[0,2],height:[90,240],diameter:[80,170],depth:[0,27],ribs:[0,32],twist:[-160,160],wall10:[20,60]}
  function check(opts) {
    for (const [key,[low,high]] of Object.entries(limits)) {
      const v = opts[key]
      if (!Number.isInteger(v) || v<low || v>high || key==='ribs' && v%4) {
        throw new RangeError('Out of range parameter '+key)
      }
    }
  }
  const N=192, levels=64, quadrant=N/4
  const {cos,sin,hypot,sqrt,max}=Math
  const samples=Array.from({length:levels+1},(_,i)=>Math.round(i*10000/levels))
  // Each private table retains only the most recent set of numeric inputs.
  // No returned typed array is ever retained or shared with another build.
  function table(make){
    let previousA, previousB, result
    return (a,b)=>{
      if(!result||a!==previousA||b!==previousB){
        const next=make(a,b)
        previousA=a;previousB=b;result=next
      }
      return result
    }
  }
  const sections=table((depth,ribs)=>Float64Array.from({length:quadrant},
      (_,i)=>zm('section',i,quadrant,depth,ribs)/1e6))
  const heights=table((height,wall10)=>samples.map((_,i)=>
      zm('ring_z',i,levels,height,wall10)/1000))
  const radii=table((diameter,style)=>samples.map(t=>
      zm('radius',t,diameter,style)/1000))
  const directions=table(twist=>samples.map(t=>{
    const phase=zm('spin',t,twist)*Math.PI/180000
    const row=new Float64Array(N*2)
    for(let j=0;j<N;j++){
      const a=phase+tau*j/N
      row[2*j]=cos(a)
      row[2*j+1]=sin(a)
    }
    return row
  }))
  const topology=table(n=>{
    const f=new Uint16Array(n*N*6), base=n*N, bottom=(n-1)*N
    let at=0
    function tri(i,j,k){f[at++]=i; f[at++]=j; f[at++]=k}
    for(let r=0;r+1<n;r++)for(let j=0;j<N;j++){
      const a=r*N+j,b=r*N+(j+1)%N
      tri(a,b,a+N)
      tri(b,b+N,a+N)
    }
    for(let j=0;j<N;j++){
      const k=(j+1)%N
      tri(base,k,j)
      tri(base+1,bottom+j,bottom+k)
    }
    if(at!==f.length)throw new Error('Incomplete topology')
    return f
  })
  function build(opts) {
    check(opts)
    const {style,height,diameter,depth,ribs,twist,wall10} = opts
    const wall=wall10/10
    const gain=sections(depth,ribs),zs=heights(height,wall10),rs=radii(diameter,style),trig=directions(twist)
    const rings=[], body=samples.map((_,i)=>({z:zs[i],r:rs[i],dir:trig[i]}))
    const first=body[0], last=body[levels], bevel=Math.min(1.8,wall*.55)
    function ring(station,z,offset,light) {
      rings.push({r:station.r,dir:station.dir,z,offset,light})
    }
    // Fillet the foot into the flat bottom.
    for(let i=0;i<=4;i++) {
      const a=Math.PI*i/8
      ring(first,bevel*(1-Math.cos(a)),bevel*(Math.sin(a)-1),.78+.04*i)
    }
    for (const s of body) ring(s,s.z,0,.93+.07*Math.min(1,s.z/22))
    // Eight steps across the half-round rim. The endpoints are wall vertices.
    for(let i=1;i<8;i++) {
      const a=Math.PI*i/8
      ring(last,last.z+wall*.5*Math.sin(a),wall*.5*(Math.cos(a)-1),1-.055*i/8)
    }
    for(let i=levels;i>=0;i--) {
      const s=body[i]
      ring(s,s.z,-wall,.37+.57*Math.pow(s.z/height,6))
    }
    const count=rings.length*N+2
    const p=new Float32Array(count*3), normals=new Float32Array(count*3), tone=new Float32Array(count)
    const faces=topology(rings.length).slice()
    if(count>65535) throw new Error('16-bit index budget exceeded')
    let z0=0, maximum=0
    for(const s of rings) {
      for(let j=0;j<N;j++) {
        const r=s.r*gain[j%quadrant]+s.offset
        if (!(r>0)) throw new Error('Wall intersects the central axis')
        p[z0*3]=s.dir[j*2]*r
        p[z0*3+1]=s.dir[j*2+1]*r
        p[z0*3+2]=s.z
        tone[z0]=s.light
        maximum=max(maximum,r)
        z0++
      }
    }
    const base=z0, floor=z0+1
    p[3*floor+2]=first.z
    tone[base]=.7
    tone[floor]=.25
    let volume6=0
    for(let i=0;i<faces.length;i+=3){
      const a=3*faces[i],b=3*faces[i+1],c=3*faces[i+2]
      const u=p[b]-p[a],v=p[b+1]-p[a+1],w=p[b+2]-p[a+2]
      const x=p[c]-p[a],y=p[c+1]-p[a+1],z=p[c+2]-p[a+2]
      const nx=v*z-w*y,ny=w*x-u*z,nz=u*y-v*x
      const len=sqrt(nx*nx+ny*ny+nz*nz)
      if(!(len>1e-10))throw new Error('Zero-area facet')
      volume6+=p[a]*nx+p[a+1]*ny+p[a+2]*nz
      const dx=nx/len,dy=ny/len,dz=nz/len
      normals[a]+=dx;normals[a+1]+=dy;normals[a+2]+=dz
      normals[b]+=dx;normals[b+1]+=dy;normals[b+2]+=dz
      normals[c]+=dx;normals[c+1]+=dy;normals[c+2]+=dz
    }
    if(!(volume6>0))throw new Error('Unclosed or reversed mesh')
    for(let i=0;i<normals.length;i+=3){
      const len=hypot(normals[i],normals[i+1],normals[i+2])
      if(!(len>0))throw new Error('Invalid surface normal')
      normals[i]/=len
      normals[i+1]/=len
      normals[i+2]/=len
    }
    return {p,normals,tone,faces,height,diameter:2*maximum,volume:volume6/6000,N,rings:rings.length}
  }

  function stl(mesh) {
    const {p,faces}=mesh, n=faces.length/3
    const buffer=new ArrayBuffer(84+50*n), v=new DataView(buffer)
    const label='Quarta / ZMath Code | closed triangle mesh | millimetres'
    for(let i=0;i<label.length;i++)v.setUint8(i,label.charCodeAt(i))
    v.setUint32(80,n,true)
    let pos=84
    function put(x){v.setFloat32(pos,x,true);pos+=4}
    for(let m=0;m<faces.length;m+=3) {
      const a=3*faces[m],b=3*faces[m+1],c=3*faces[m+2]
      const u=p[b]-p[a],w=p[b+1]-p[a+1],r=p[b+2]-p[a+2]
      const x=p[c]-p[a],y=p[c+1]-p[a+1],z=p[c+2]-p[a+2]
      const nx=w*z-r*y,ny=r*x-u*z,nz=u*y-w*x
      const scale=1/Math.hypot(nx,ny,nz)
      put(nx*scale);put(ny*scale);put(nz*scale)
      for(let j=0;j<3;j++) {
        const id=3*faces[m+j]
        put(p[id]);put(p[id+1]);put(p[id+2])
      }
      pos+=2
    }
    return buffer
  }
  function obj(mesh){
    const {p,normals,faces}=mesh
    const parts=['# Quarta / ZMath Code\n# units mm\no Quarta\n']
    for(const array of [p,normals]){
      const prefix=array===p?'v ':'vn '
      for(let i=0;i<array.length;i+=3){
        parts.push(prefix+array[i].toFixed(7)+' '+array[i+1].toFixed(7)+' '+array[i+2].toFixed(7)+'\n')
      }
    }
    parts.push('s 1\n')
    for(let i=0;i<faces.length;i+=3){
      const a=faces[i]+1,b=faces[i+1]+1,c=faces[i+2]+1
      parts.push('f '+a+'//'+a+' '+b+'//'+b+' '+c+'//'+c+'\n')
    }
    return parts.join('')
  }
  Object.defineProperty(globalThis,'Quarta',{value:Object.freeze({build,stl,obj,presets:Object.freeze(presets)})})
})()
