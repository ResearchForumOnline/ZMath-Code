;(function () {
'use strict'
const $=id=>document.getElementById(id)
let canvas=$('model')
const stage=$('stage'),shadow=$('shadow')
const clamp=(v,lo,hi)=>Math.min(hi,Math.max(lo,v))
const dot=(a,b)=>a[0]*b[0]+a[1]*b[1]+a[2]*b[2]
function bounds(w,h,m,yaw,pitch,zoom) {
  const s=Math.sin(yaw),c=Math.cos(yaw),sp=Math.sin(pitch),cp=Math.cos(pitch)
  const right=[-s,c,0],up=[-c*sp,-s*sp,cp],eye=[c*cp,s*cp,sp]
  const height=cp*m.height+Math.abs(sp)*m.diameter*.88
  const fit=Math.min(w*.76/m.diameter,(h-(w<600?109:96))/height)
  const scale=fit*zoom,cy=h/2+(w<600?3:-7)
  return {right,up,eye,w,h,scale,cy}
}

function webgl(view) {
  const gl=view.getContext('webgl',{alpha:true,antialias:true,premultipliedAlpha:false,preserveDrawingBuffer:true})
  if(!gl)throw new Error('Use canvas')
  const program=gl.createProgram()
  function attach(type,src) {
    const sh=gl.createShader(type)
    gl.shaderSource(sh,src)
    gl.compileShader(sh)
    if(!gl.getShaderParameter(sh,gl.COMPILE_STATUS))throw new Error(gl.getShaderInfoLog(sh))
    gl.attachShader(program,sh)
  }
  attach(gl.VERTEX_SHADER,[
    'attribute vec3 pos,normal;',
    'attribute float ambient;',
    'uniform vec3 right,up,eye;',
    'uniform vec4 frame;',
    'varying mediump vec3 N;',
    'varying mediump float occlusion;',
    'void main(){',
    ' vec3 p=pos-vec3(0.,0.,frame.z);',
    ' gl_Position=vec4(dot(p,right)*frame.x,dot(p,up)*frame.y+frame.w,-dot(p,eye)*.002,1.);',
    ' N=vec3(dot(normal,right),dot(normal,up),dot(normal,eye));',
    ' occlusion=ambient;',
    '}'
  ].join('\n'))
  attach(gl.FRAGMENT_SHADER,[
    'precision mediump float;',
    'uniform vec3 clay;',
    'uniform int wire;',
    'varying mediump vec3 N;',
    'varying mediump float occlusion;',
    'void main(){',
    ' if(wire==2){gl_FragColor=vec4(.07,.21,.19,1.);return;}',
    ' vec3 n=normalize(N);',
    ' float key=max(dot(n,normalize(vec3(-.58,.66,.51))),0.);',
    ' float fill=max(dot(n,normalize(vec3(.81,.22,.53))),0.);',
    ' float edge=pow(clamp(1.-n.z,0.,1.),3.);',
    ' float bounce=max(0.,-n.y)*.11;',
    ' float band=pow(max(0.,dot(n,normalize(vec3(-.42,.36,.83)))),14.);',
    ' float shine=pow(max(0.,dot(n,normalize(vec3(-.53,.46,.71)))),50.);',
    ' float soft=pow(max(0.,dot(n,normalize(vec3(.72,.27,.65)))),29.);',
    ' vec3 tint=clay*(.42+.73*key+.24*fill+bounce);',
    ' tint+=vec3(.99,1.,.98)*(.16*band+.31*shine+.15*soft+.18*edge);',
    ' tint*=vec3(1.02,1.,.971)*occlusion;',
    ' float grain=fract(52.982*fract(dot(gl_FragCoord.xy,vec2(.06711056,.00583715))));',
    ' tint+=vec3(.014*(grain-.5));',
    ' if(wire==1)tint=mix(tint,vec3(.82,.90,.85),.67);',
    ' gl_FragColor=vec4(tint,1.);',
    '}'
  ].join('\n'))
  gl.linkProgram(program)
  if(!gl.getProgramParameter(program,gl.LINK_STATUS))throw new Error(gl.getProgramInfoLog(program))
  gl.useProgram(program)
  const buffers={}
  for(const name of ['pos','normal','ambient','face','edge'])buffers[name]=gl.createBuffer()
  const uniforms={}
  for(const name of ['right','up','eye','frame','clay','wire'])uniforms[name]=gl.getUniformLocation(program,name)
  const bind=(key,data,size)=>{
    gl.bindBuffer(gl.ARRAY_BUFFER,buffers[key])
    gl.bufferData(gl.ARRAY_BUFFER,data,gl.STATIC_DRAW)
    const index=gl.getAttribLocation(program,key)
    gl.enableVertexAttribArray(index)
    gl.vertexAttribPointer(index,size,gl.FLOAT,false,0,0)
  }
  function upload(kind,data){
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER,buffers[kind])
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER,data,gl.STATIC_DRAW)
  }
  let last
  gl.enable(gl.DEPTH_TEST)
  gl.enable(gl.CULL_FACE)
  gl.clearColor(0,0,0,0)
  view.addEventListener('webglcontextlost',e=>{e.preventDefault();switchToCanvas()})
  return {ratio:2,draw(m,frame,color,wire) {
    if(last!==m) {
      bind('pos',m.p,3);bind('normal',m.normals,3);bind('ambient',m.tone,1)
      upload('face',m.faces);upload('edge',m.edges)
      last=m
    }
    const {w,h,scale,cy,up,eye,right}=frame
    gl.viewport(0,0,view.width,view.height)
    gl.clear(gl.COLOR_BUFFER_BIT|gl.DEPTH_BUFFER_BIT)
    gl.uniform3fv(uniforms.right,right)
    gl.uniform3fv(uniforms.up,up)
    gl.uniform3fv(uniforms.eye,eye)
    gl.uniform4f(uniforms.frame,2*scale/w,2*scale/h,m.height/2,1-2*cy/h)
    gl.uniform3fv(uniforms.clay,color)
    gl.uniform1i(uniforms.wire,wire?1:0)
    if(wire){gl.enable(gl.POLYGON_OFFSET_FILL);gl.polygonOffset(1,1)}
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER,buffers.face)
    gl.drawElements(gl.TRIANGLES,m.faces.length,gl.UNSIGNED_SHORT,0)
    if(wire) {
      gl.disable(gl.POLYGON_OFFSET_FILL)
      gl.uniform1i(uniforms.wire,2)
      gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER,buffers.edge)
      gl.drawElements(gl.LINES,m.edges.length,gl.UNSIGNED_SHORT,0)
    }
  }}
}

// Offline fallback. Orthographic projection and a per-pixel depth buffer
// give the same cavity and silhouette even when WebGL is disabled.
function software(view){
  const ctx=view.getContext('2d')
  let image,depth,vertices
  return {ratio:1.2,draw(m,f,color,wire){
    const W=view.width,H=view.height
    if(!image||image.width!==W||image.height!==H) {
      image=ctx.createImageData(W,H);depth=new Float32Array(W*H)
    }
    const pixels=image.data
    pixels.fill(0);depth.fill(-Infinity)
    const {p,normals,faces,tone}=m
    if(!vertices||vertices.length!==2*p.length)vertices=new Float32Array(p.length*2)
    const P=vertices
    const dpr=W/f.w
    for(let i=0,j=0;i<p.length;i+=3,j+=6){
      const coord=[p[i],p[i+1],p[i+2]-m.height*.5]
      P[j]=W/2+dot(coord,f.right)*f.scale*dpr
      P[j+1]=(f.cy-dot(coord,f.up)*f.scale)*dpr
      P[j+2]=dot(coord,f.eye)
      const v=[normals[i],normals[i+1],normals[i+2]]
      const x=dot(v,f.right),y=dot(v,f.up),z=dot(v,f.eye)
      const key=Math.max(0,-.58*x+.66*y+.51*z)
      const value=.42+.73*key+.24*Math.max(0,.81*x+.22*y+.53*z)+.11*Math.max(0,-y)
      const shine=.21*Math.pow(Math.max(0,-.42*x+.36*y+.83*z),14)+
        .26*Math.pow(Math.max(0,-.53*x+.46*y+.71*z),45)+.16*Math.pow(1-clamp(z,0,1),3)
      for(let k=0;k<3;k++) {
        const lit=(color[k]*value+shine)*tone[i/3]
        P[j+3+k]=255*(wire ? .33*lit+.58 : lit)
      }
    }
    for(let i=0;i<faces.length;i+=3) {
      const a=6*faces[i],b=6*faces[i+1],c=6*faces[i+2]
      const ax=P[a],ay=P[a+1],bx=P[b],by=P[b+1],cx=P[c],cy=P[c+1]
      const area=(bx-ax)*(cy-ay)-(by-ay)*(cx-ax)
      if(area>=-1e-8)continue
      const x0=Math.max(0,Math.floor(Math.min(ax,bx,cx))),x1=Math.min(W-1,Math.ceil(Math.max(ax,bx,cx)))
      const y0=Math.max(0,Math.floor(Math.min(ay,by,cy))),y1=Math.min(H-1,Math.ceil(Math.max(ay,by,cy)))
      for(let y=y0;y<=y1;y++)for(let x=x0;x<=x1;x++){
        const u=((x+.5-ax)*(cy-ay)-(y+.5-ay)*(cx-ax))/area
        const v=((bx-ax)*(y+.5-ay)-(by-ay)*(x+.5-ax))/area
        const t=1-u-v
        if(u<0||v<0||t<0)continue
        const at=y*W+x, z=t*P[a+2]+u*P[b+2]+v*P[c+2]
        if(z<=depth[at])continue
        depth[at]=z
        for(let k=0;k<3;k++)pixels[4*at+k]=t*P[a+3+k]+u*P[b+3+k]+v*P[c+3+k]
        pixels[4*at+3]=255
      }
    }
    if(wire)for(let i=0;i<m.edges.length;i+=2){
      const a=m.edges[i]*6,b=m.edges[i+1]*6,dx=P[b]-P[a],dy=P[b+1]-P[a+1]
      const steps=Math.max(1,Math.ceil(Math.max(Math.abs(dx),Math.abs(dy))))
      for(let j=0;j<=steps;j++){
        const t=j/steps,x=Math.floor(P[a]+t*dx),y=Math.floor(P[a+1]+t*dy)
        if(x<0||x>=W||y<0||y>=H)continue
        const id=y*W+x
        if(P[a+2]+t*(P[b+2]-P[a+2])>=depth[id]-1){
          pixels[id*4]=24;pixels[id*4+1]=59;pixels[id*4+2]=55;pixels[id*4+3]=255
        }
      }
    }
    ctx.putImageData(image,0,0)
  }}
}

function edges(m){
  const lines=[],N=m.N
  for(let i=0;i<m.rings;i++)for(let j=0;j<N;j++){
    const id=i*N+j
    if(j%3===0&&i+1<m.rings)lines.push(id,id+N)
    if(i%4===0||i===m.rings-1)lines.push(id,i*N+(j+1)%N)
  }
  return new Uint16Array(lines)
}

let renderer,model,options={...Quarta.presets[0]},wire=false,color,spinning=false
let yaw=.85,pitch=.35,zoom=1,redraw=0,rebuild=true,last=0,noticeTimer
const pointers=new Map(), params=['height','diameter','wall','twist','depth','ribs']
const styles=[...document.querySelectorAll('#profiles button')]
const finishes=[...document.querySelectorAll('#colors button')]
function notify(msg) {
  const note=$('notice')
  note.textContent=msg;note.hidden=false
  clearTimeout(noticeTimer);noticeTimer=setTimeout(()=>note.hidden=true,3600)
}
function updateMesh() {
  model=Quarta.build(options)
  model.edges=edges(model)
  $('dimensions').textContent='Ø '+Math.round(model.diameter)+' × '+model.height+' mm'
  $('volume').textContent=model.volume.toFixed(1)+' cm³'
  $('faces').textContent=(model.faces.length/3).toLocaleString('en-US')
  rebuild=false
}
function queue(){
  if(!redraw)redraw=requestAnimationFrame(draw)
}
function draw(t){
  redraw=0
  if(rebuild)updateMesh()
  if(spinning){
    yaw+=Math.min(.05,(t-last)/1000)*.54
    queue()
  }
  last=t
  const w=stage.clientWidth,h=stage.clientHeight
  if(!w||!h)return
  const pixelRatio=Math.min(window.devicePixelRatio||1,renderer.ratio)
  if(canvas.width!==Math.round(w*pixelRatio))canvas.width=Math.round(w*pixelRatio)
  if(canvas.height!==Math.round(h*pixelRatio))canvas.height=Math.round(h*pixelRatio)
  const f=bounds(w,h,model,yaw,pitch,zoom)
  const base=f.cy+model.height/2*f.scale*Math.cos(pitch)
  const diameter=model.diameter*f.scale
  Object.assign(shadow.style,{left:w*.5+'px',top:base+'px',width:diameter*1.27+'px',
    height:Math.max(22,diameter*.79*Math.sin(pitch)+14)+'px',opacity:String(clamp(Math.sin(pitch)*4,0,.88))})
  renderer.draw(model,f,color,wire)
}
function spin(on){
  spinning=on
  $('spin').setAttribute('aria-pressed',String(on))
  $('playicon').setAttribute('href',on?'#v-pause':'#v-play')
  $('playtext').textContent=on?'Pause':'Spin'
  if(on)queue()
}
function fit(){
  spin(false);yaw=.85;pitch=.35;zoom=1;queue()
}
function changeZoom(factor){zoom=clamp(zoom*factor,.6,2.8);queue()}
function move(dx,dy){
  yaw-=dx*.012
  pitch=clamp(pitch+dy*.009,-1.46,1.46)
  queue()
}
function connect(){
  canvas.addEventListener('pointerdown',e=>{
    if(e.button!==0)return
    spin(false)
    canvas.setPointerCapture(e.pointerId)
    pointers.set(e.pointerId,[e.clientX,e.clientY])
    canvas.classList.add('dragging')
  })
  canvas.addEventListener('pointermove',e=>{
    const old=pointers.get(e.pointerId)
    if(!old)return
    const x=e.clientX,y=e.clientY
    if(pointers.size===1)move(x-old[0],y-old[1])
    if(pointers.size===2){
      const other=[...pointers.values()].find(p=>p!==old)
      const span=Math.hypot(old[0]-other[0],old[1]-other[1])
      if(span>2)changeZoom(Math.hypot(x-other[0],y-other[1])/span)
    }
    pointers.set(e.pointerId,[x,y])
  })
  for(const name of ['pointerup','pointercancel','lostpointercapture'])canvas.addEventListener(name,e=>{
    pointers.delete(e.pointerId)
    if(!pointers.size)canvas.classList.remove('dragging')
  })
  canvas.addEventListener('wheel',e=>{
    e.preventDefault()
    changeZoom(Math.exp(-Math.sign(e.deltaY)*.095))
  },{passive:false})
  canvas.addEventListener('keydown',e=>{
    const a={ArrowLeft:[-12,0],ArrowRight:[12,0],ArrowUp:[0,12],ArrowDown:[0,-12]}
    if(a[e.key]){spin(false);move(...a[e.key])}
    else if(e.key==='+'||e.key==='=')changeZoom(1.12)
    else if(e.key==='-')changeZoom(1/1.12)
    else if(e.key==='0')fit()
    else return
    e.preventDefault()
  })
}
function switchToCanvas(){
  const fresh=canvas.cloneNode(false)
  canvas.replaceWith(fresh);canvas=fresh;pointers.clear()
  renderer=software(canvas);connect();queue()
}
function mode(value){
  wire=value
  $('solid').setAttribute('aria-pressed',String(!wire))
  $('mesh').setAttribute('aria-pressed',String(wire))
  queue()
}
function glaze(button){
  const hex=button.style.getPropertyValue('--clay').trim()
  color=[1,3,5].map(i=>parseInt(hex.slice(i,i+2),16)/255)
  for(const b of finishes)b.setAttribute('aria-pressed',String(b===button))
  $('glaze').textContent=button.title
  queue()
}
function refresh(key){
  const slider=$(key), n=$('n-'+key)
  const val=key==='wall'?options.wall10/10:options[key]
  slider.value=n.value=val
  slider.style.setProperty('--progress',100*(val-Number(slider.min))/(Number(slider.max)-Number(slider.min))+'%')
}
function change(key,value){
  const slider=$(key)
  if(Number.isFinite(value)){
    const min=+slider.min,step=Number(slider.step)||1
    const v=clamp(min+Math.round((value-min)/step)*step,min,+slider.max)
    if(key==='wall')options.wall10=Math.round(v*10)
    else options[key]=v
    rebuild=true;queue()
  }
  refresh(key)
}
for(const key of params) {
  const slider=$(key), n=$('n-'+key)
  n.min=slider.min;n.max=slider.max;n.step=slider.step||'1'
  slider.oninput=()=>change(key,slider.valueAsNumber)
  n.onchange=()=>change(key,n.valueAsNumber)
  n.onkeydown=e=>{
    if(e.key==='Enter')n.blur()
    if(e.key==='Escape'){refresh(key);n.blur()}
  }
}
function profile(index){
  options={...Quarta.presets[index]}
  for(const key of params)refresh(key)
  for(const b of styles)b.setAttribute('aria-pressed',String(+b.dataset.style===index))
  $('name').textContent=['Arc','Bloom','Column'][index]
  $('number').textContent='Vessel 0'+(index+1)
  rebuild=true;zoom=1;queue()
}
styles.forEach((b,i)=>b.onclick=()=>profile(i))
finishes.forEach(b=>b.onclick=()=>glaze(b))
$('solid').onclick=()=>mode(false)
$('mesh').onclick=()=>mode(true)
$('spin').onclick=()=>spin(!spinning)
$('out').onclick=()=>changeZoom(1/1.16)
$('in').onclick=()=>changeZoom(1.16)
$('fit').onclick=fit
$('reset').onclick=()=>{fit();mode(false);profile(0);glaze(finishes[0])}
function menu(open){
  $('formats').hidden=!open
  $('export').setAttribute('aria-expanded',String(open))
}
$('export').onclick=()=>menu($('formats').hidden)
document.addEventListener('click',event=>{
  if(!$('formats').contains(event.target)&&!$('export').contains(event.target))menu(false)
})
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!$('formats').hidden){menu(false);$('export').focus()}})
function save(format){
  menu(false)
  try{
    if(rebuild)updateMesh()
    const blob=new Blob([Quarta[format](model)],{type:format==='stl'?'model/stl':'text/plain'})
    const url=URL.createObjectURL(blob)
    const link=document.createElement('a')
    link.href=url
    link.download='Quarta-'+$('name').textContent+'-'+options.height+'mm.'+format
    document.body.appendChild(link)
    link.click()
    link.remove()
    setTimeout(()=>URL.revokeObjectURL(url),30000)
    notify(format.toUpperCase()+' prepared in millimetres')
  }catch(error){notify('Export failed. '+error.message)}
}
$('stl').onclick=()=>save('stl')
$('obj').onclick=()=>save('obj')
try {renderer=webgl(canvas);connect()}catch(error){switchToCanvas()}
if('ResizeObserver' in window)new ResizeObserver(queue).observe(stage)
window.addEventListener('resize',queue)
profile(0)
glaze(finishes[0])
})()
