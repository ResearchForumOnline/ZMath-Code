// Presentation only. geometry.zm owns the camera, projection and contact tests.
(() => {
'use strict'
const by = id => document.getElementById(id)
const g = (name,...a) => ZMath_geometry.zmathNumber('geo_'+name,...a)
const Q = g('scale')
const ctx = by('view').getContext('2d')
const fields = ['x','y','z']
const eye = [5*Q,4*Q,-10*Q]
const unit = p => [0,1,2].map(i=>g('unit',i,...p))
const forward = unit(eye.map(x=>-x))
const right = unit([forward[2],0,-forward[0]])
const up = unit([0,1,2].map(i=>g('cross',i,...forward,...right)))
const box = [-128,-256,-256,128,256,256]
const start = [-768,0,0]
const project = p => {
  const [x,y,z] = [right,up,forward].map(row=>g('view',...p,...eye,...row))
  return [g('px',x,z,1520,1740),g('py',y,z,960,1740)]
}
const path = (pts,stroke,w,fill,dash=[]) => {
  ctx.beginPath()
  pts.forEach(([x,y],i)=>i===0?ctx.moveTo(x,y):ctx.lineTo(x,y))
  if(fill){ctx.closePath();ctx.fillStyle=fill;ctx.fill()}
  ctx.lineWidth=w;ctx.strokeStyle=stroke;ctx.setLineDash(dash);ctx.stroke();ctx.setLineDash([])
}
const line = (a,b,c,w,dash) => path([project(a),project(b)],c,w,null,dash)
const dot = (p,ink,label,dy) => {
  const [x,y]=project(p)
  ctx.beginPath();ctx.arc(x,y,14,0,2*Math.PI);ctx.fillStyle=ink;ctx.fill()
  ctx.lineWidth=5;ctx.strokeStyle='#ffffff';ctx.stroke()
  ctx.font='bold 28px Segoe UI, sans-serif';ctx.textAlign='center';ctx.fillStyle=ink;ctx.fillText(label,x,y+dy)
}
const corners=Array.from({length:8},(_,i)=>project([0,1,2].map(k=>box[k+((i>>k)&1)*3])))
const floor=[]
for(let i=-4;i<=4;i++){
  floor.push([[-4*Q,-Q,i*Q],[4*Q,-Q,i*Q]],[ [i*Q,-Q,-4*Q],[i*Q,-Q,4*Q] ])
}
const grid=floor.map(pair=>pair.map(project))
const sat = p => g('sphere_box',...p,0,...box)
const segment = (a,b) => g('segment_box',...a,...b,...box)
// Intersect the original segment before rounding. The reverse hit gives the exit.
const boundary = (a,b) => [0,1,2].map(i=>g('entry',i,...a,...b,...box))
function draw() {
  const end=fields.map(k=>Number(by(k).value))
  fields.forEach((k,i)=>by('v'+k).value=(end[i]/Q).toFixed(3))
  document.querySelectorAll('[data-xyz]').forEach(b=>b.setAttribute('aria-pressed',String(b.dataset.xyz===end.join(','))))
  const hit=sat(end), pass=segment(start,end)
  for(const [id,res] of [['point',hit],['line',pass]]){
    by(id).dataset.hit=String(!!res)
    by(id).textContent=res?'Contact':'Clear'
  }
  by('why').textContent=hit?'B is inside the box or touching a face. Both tests detect the collision.':pass?'B is clear, yet the path touched the box. Testing the entire step catches this missed collision.':'The point travelled from A to B without touching the box. Both tests agree.'
  ctx.clearRect(0,0,1520,920)
  ctx.lineJoin='round';ctx.lineCap='round'
  grid.forEach(pair=>path(pair,'#b9cfca',2))
  path([0,1,5,4].map(i=>corners[i]),'#86aea6',2,'#739e9280')
  ;[[0,2,6,4],[4,6,7,5],[0,1,3,2],[2,3,7,6],[1,5,7,3]].forEach((face,i)=>
    path(face.map(j=>corners[j]),'#237268',3,['#4db3a029','#75bbad45','#69cebc80','#b2ebdbba','#36948277'][i]))
  const foot=[end[0],-Q,end[2]]
  line(foot,end,'#795b4b',3,[6,10])
  line(start,end,'#ffffff',13)
  line(start,end,'#1b404f',6)
  if(pass) {
    const entry=boundary(start,end),exit=hit?end:boundary(end,start)
    if(entry.every((v,i)=>exit[i]===v)){
      const [x,y]=project(entry)
      ctx.beginPath();ctx.arc(x,y,13,0,2*Math.PI);ctx.fillStyle='#008476';ctx.fill()
      if(!hit) by('why').textContent='The path grazed the box. Even a single point on its edge counts as contact.'
    }else line(entry,exit,'#008476',13)
  }
  dot(start,'#193d49','A',49)
  dot(end,'#c44520','B',-30)
}
function set(values){fields.forEach((k,i)=>by(k).value=values[i]);draw()}
fields.forEach(k=>by(k).addEventListener('input',draw))
by('reset').onclick=()=>set([768,0,0])
document.querySelectorAll('[data-xyz]').forEach(b=>b.onclick=()=>set(b.dataset.xyz.split(',')))
draw()
})()
