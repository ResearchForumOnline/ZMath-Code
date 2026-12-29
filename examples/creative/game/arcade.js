'use strict';
(() => {
 const $=id=>document.getElementById(id);
 const root=globalThis.ZMath_orbit, N=root.zmathNumber, B=root.zmathCall;
 const canvas=$('game'), g=canvas.getContext('2d'), sky=$('sky'), bg=sky.getContext('2d');
 const TAU=2*Math.PI, S=720, C=360, R=198, SPAN=85, START=165*Math.PI/180, STEP=1000/60;
 const cream='#fff7de', ink='#21163c', teal='#7cfbe2';
 const reduced=matchMedia('(prefers-reduced-motion: reduce)').matches;
 const clamp=(x,a,b)=>Math.max(a,Math.min(b,x));
 const view=s=>({angle:Number(s&32767n),r:Number(s>>15n&1023n),gate:Number(s>>25n&63n),stars:Number(s>>31n&31n),
  streak:Number(s>>36n&31n),hp:Number(s>>41n&3n),score:Number(s>>43n&8191n),event:Number(s>>56n&3n),result:Number(s>>58n&3n)});
 let state=B('boot'), v=view(state), seed=7, tracks=[], target=1, mode='ready', time=0, accumulator=0, last=0;
 let trail=[], fx=[], flash=0, smile=0, bump=0, best=0, sound=false, synth=null, run=0, previous=0;
 let dpr=1, planet, px=1, animId=0;
 const goal=24;
 try{best=clamp(parseInt(localStorage.getItem('orbit-spritz-record-v1'),10)||0,0,9999)}catch{}
 const scoreText=n=>String(n).padStart(4,'0');
 const lives=$('lives');
 for(let i=0;i<2;i++)lives.appendChild(lives.firstElementChild.cloneNode(true));
 const dots=[...document.querySelectorAll('.dots i')];
 function route(){
  tracks=Array.from({length:36},(_,i)=>({a:N('gate_angle',i),layout:N('gate',i,seed)}));
 }
 function show(){
  $('score').textContent=scoreText(v.score);
  $('best').textContent=scoreText(best);
  $('stars').textContent=v.stars;
  const lap=Math.min(6,1+Math.floor(v.gate/6));
  $('lap').textContent='Lap '+lap+' / 6';
  dots.forEach((dot,i)=>dot.classList.toggle('lit',i<lap));
  [...lives.children].forEach((el,i)=>el.classList.toggle('lost',i>=v.hp));
  lives.setAttribute('aria-label',v.hp+' hearts remaining');
 }
 function ui(){
  const live=mode==='play',paused=mode==='pause',done=mode==='end',won=v.result===1;
  const text=live?'Switch rings':paused?'Resume':done?'Play again':'Launch';
  $('actionText').textContent=text;
  $('action').classList.toggle('switch',live);
  $('pause').disabled=!(live||paused);
  $('pause').classList.toggle('enabled',paused);
  $('pause').setAttribute('aria-label',paused?'Resume':'Pause');
  $('pause').title=paused?'Resume (P)':'Pause (P)';
  $('retry').title='Restart (R)';
  $('notice').hidden=!paused&&!done;
  if(paused||done){
   $('outcome').textContent=paused?'Paused':won?'Star shower!':v.result===2?'Out of hearts':'Six laps flown';
   $('outcomeDetail').textContent=paused?'Tap to resume':v.stars+' / 24 stars   ·   '+v.score+' points';
  }
  if(done){
   $('message').innerHTML=won?'<strong>All 24 stars caught!</strong><br>'+(v.score>previous?'A new personal best.':'Try a longer streak for more points.'):
    '<strong>'+v.stars+' stars caught.</strong><br>'+(v.result===2?'Switch before the spikes arrive.':'Aim for 24 stars next time.');
  }else{
   $('message').innerHTML='Catch <strong>24 stars</strong> in six laps.<br>Switch rings to dodge the <em>spikes.</em>';
  }
  $('hint').textContent=done?'Press Space or tap to fly again.':paused?'Press P or tap the orbit to resume.':'Tap the orbit or press Space to switch.';
  $('announce').textContent=done?$('outcome').textContent+'. '+$('outcomeDetail').textContent:
   live?'Flying clockwise. Switch rings to catch stars.':paused?'Paused':'Ready for launch.';
  show();
 }
 function tone(hz,seconds=.09,delay=0,shape='sine',end=hz*1.04){
  if(!sound||!synth||synth.state!=='running')return;
  const start=synth.currentTime+delay, osc=synth.createOscillator(), amp=synth.createGain();
  osc.type=shape;osc.frequency.setValueAtTime(hz,start);osc.frequency.exponentialRampToValueAtTime(end,start+seconds);
  amp.gain.setValueAtTime(.0001,start);amp.gain.exponentialRampToValueAtTime(.065,start+.008);
  amp.gain.exponentialRampToValueAtTime(.0001,start+seconds);
  osc.connect(amp).connect(synth.destination);osc.start(start);osc.stop(start+seconds+.02);
 }
 function mute(){
  if(!synth){
   try{synth=new (window.AudioContext||window.webkitAudioContext)()}
   catch{$('sound').disabled=true;$('sound').title='Audio unavailable';return}
  }
  sound=!sound;
  if(sound){synth.resume().then(()=>tone(690,.12)).catch(()=>{})}
  else{synth.suspend().catch(()=>{})}
  $('sound').classList.toggle('enabled',sound);
  $('sound').setAttribute('aria-pressed',String(sound));
  $('sound').setAttribute('aria-label',sound?'Mute sound':'Turn sound on');
 }
 function start(){
  seed=(7+run*13)%32;run++;route();
  state=B('boot');v=view(state);target=1;previous=best;
  trail=[];fx=[];flash=0;smile=0;bump=0;
  mode='play';accumulator=0;last=performance.now();ui();
  tone(420,.13,0,'sine',840);
 }
 function pause(){
  if(mode==='play')mode='pause';
  else if(mode==='pause'){mode='play';last=performance.now();accumulator=0}
  else return;
  ui();
 }
 function action(lane){
  if(mode==='ready'||mode==='end'){start();return}
  if(mode==='pause'){pause();return}
  const aim=(lane===0||lane===1)?lane:1-target;
  if(aim!==target){target=aim;tone(target?470:570,.08,0,'sine',target?740:340)}
 }
 $('action').addEventListener('click',()=>action());$('pause').addEventListener('click',pause);
 $('retry').addEventListener('click',start);$('sound').addEventListener('click',mute);
 canvas.addEventListener('pointerdown',ev=>{
  if(!ev.isPrimary||ev.button!==0)return;ev.preventDefault();action();
 });
 window.addEventListener('keydown',e=>{
  if(e.altKey||e.ctrlKey||e.metaKey)return;
  if(!['Space','Enter','ArrowUp','ArrowDown','KeyP','Escape','KeyR','KeyM'].includes(e.code))return;
  if(e.code==='Enter'&&e.target instanceof HTMLButtonElement)return;
  if(e.code==='Space'&&e.target instanceof HTMLButtonElement&&e.target.matches(':focus-visible')&&e.target!==$('action'))return;
  e.preventDefault();if(e.repeat)return;
  if(e.code==='KeyP'||e.code==='Escape')pause();
  else if(e.code==='KeyR')start();
  else if(e.code==='KeyM')mute();
  else action(e.code==='ArrowUp'?1:e.code==='ArrowDown'?0:undefined);
 });
 // A click on a tool must never capture the next flight command.
 for(const tool of document.querySelectorAll('.tool'))tool.addEventListener('click',e=>{if(e.detail)tool.blur()});
 const standby=()=>{if(mode==='play')pause()};
 document.addEventListener('visibilitychange',()=>{if(document.hidden)standby()});
 window.addEventListener('blur',standby);
 function xy(angle,lane){
  let a=START+angle*TAU/3600, r=R+SPAN*lane;
  return [C+Math.cos(a)*r,C+Math.sin(a)*r,a];
 }
 function pop(x,y,col,n,txt=''){
  if(!reduced)for(let i=0;i<n;i++){
   const a=TAU*Math.random(),s=1+Math.random()*3.3;
   fx.push({x,y,dx:Math.cos(a)*s,dy:Math.sin(a)*s,size:2+Math.random()*5,
    col:col[i%col.length],life:36,span:36,spin:Math.random()*TAU});
  }
  if(txt)fx.push({x,y:y-28,dx:0,dy:-1.15,size:0,col:col[0],txt,life:49,span:49});
 }
 function tick(){
  const prior=v;state=B('tick',state,target,seed);v=view(state);
  const p=xy(v.angle,v.r/1000);
  trail.unshift(p);if(trail.length>27)trail.pop();
  if(!v.event)return;
  if(v.event===1){
   smile=25;pop(p[0],p[1],['#ffdf61',cream,teal],13,'+'+(v.score-prior.score));
   let base=590*Math.pow(2,Math.min(v.streak-1,6)/12);tone(base,.105);tone(base*1.5,.135,.068);
   if(v.score>best){best=v.score;try{localStorage.setItem('orbit-spritz-record-v1',String(best))}catch{}}
  }else if(v.event===2){
   flash=18;bump=10;pop(p[0],p[1],['#ff6d90','#ffa777'],18,'−1 ♥');tone(220,.24,0,'triangle',75);
  }
  show();
  if(v.result){
   mode='end';
   if(v.result===1){
    for(let i=0;i<9;i++){const pos=xy(i*400,.42);pop(pos[0],pos[1],[teal,cream,'#ff6693','#ffda52'],10)}
    [523,659,784,1047].forEach((f,i)=>tone(f,.21,i*.11));
   }else tone(330,.5,.13,'triangle',180);
   ui();
  }
 }
 function circle(c,x,y,r,color){
  c.beginPath();c.arc(x,y,r,0,TAU);c.fillStyle=color;c.fill();
 }
 function oval(c,x,y,rx,ry,fill,angle=0){
  c.beginPath();c.ellipse(x,y,rx,ry,angle,0,TAU);c.fillStyle=fill;c.fill();
 }
 function line(c,color,width){c.strokeStyle=color;c.lineWidth=width;c.stroke()}
 function path(c,d,fill,stroke,width=1){
  const p=new Path2D(d);
  if(fill){c.fillStyle=fill;c.fill(p)}
  if(stroke){c.strokeStyle=stroke;c.lineWidth=width;c.stroke(p)}
 }
 function shine(c,x,y,r,col){
  c.save();c.translate(x,y);c.scale(r,r);path(c,'M0-1Q.13-.15 1 0Q.13 .12 0 1Q-.12 .12-1 0Q-.12-.12 0-1Z',col);c.restore();
 }
 function glow(c,x,y,r,inner,outer){
  let gradient=c.createRadialGradient(x,y,0,x,y,r);
  gradient.addColorStop(0,inner);gradient.addColorStop(1,outer);
  circle(c,x,y,r,gradient);
 }
 function backdrop(){
  const w=innerWidth,h=innerHeight;
  sky.width=Math.ceil(w*dpr);sky.height=Math.ceil(h*dpr);bg.scale(dpr,dpr);
  const wash=bg.createLinearGradient(0,0,w*.8,h);
  wash.addColorStop(0,'#0d1436');wash.addColorStop(.55,'#1d1a4a');wash.addColorStop(1,'#101030');
  bg.fillStyle=wash;bg.fillRect(0,0,w,h);
  glow(bg,w*.72,h*.5,Math.min(w,h)*.73,'#50499a77','#45458d00');
  glow(bg,w*.13,h*.26,w*.47,'#532c812e','#43268500');
  glow(bg,w*.75,h*1.11,w*.55,'#304dad57','#11133000');
  let seed=1088;
  const rnd=()=>((seed=(Math.imul(seed,1664525)+1013904223)>>>0)/4294967296);
  for(let i=0;i<Math.min(1100,w*h/2200);i++){
   let x=rnd()*w,y=rnd()*h,r=rnd();
   bg.globalAlpha=.17+rnd()*.61;
   if(r>.96)shine(bg,x,y,1.6+rnd()*4,i%3===0?'#95fbe4':'#d6ceff');
   else circle(bg,x,y,.32+r*r*1.3,i%3===0?'#cba4ff':'#d7dfff');
  }
  bg.globalAlpha=1;
  for(let i=0;i<3;i++){
   const x=[.41,.96,.5][i]*w,y=[.16,.29,.89][i]*h;
   let l=bg.createLinearGradient(x,y,x-95,y+46);
   l.addColorStop(0,'#9eeefc00');l.addColorStop(1,'#a7ccff78');
   bg.beginPath();bg.moveTo(x,y);bg.lineTo(x-95,y+46);line(bg,l,1.2);
   circle(bg,x-95,y+46,1.5,'#c7d7ffe0');
  }
 }
 function buildPlanet(){
  const layer=document.createElement('canvas');layer.width=layer.height=740;
  const p=layer.getContext('2d');p.scale(2,2);p.translate(185,185);
  p.lineCap='round';p.lineJoin='round';
  glow(p,0,0,176,'#f7636246','#fe695a00');
  p.rotate(-.22);
  // A glazed citrus world. Reflected light, rind, leaves and a tilted ring.
  p.beginPath();p.ellipse(0,0,148,39,0,Math.PI,TAU);line(p,'#ca6076',17);line(p,'#ffb165',12);
  const base=p.createRadialGradient(-40,-55,5,-16,-32,151);
  base.addColorStop(0,'#fff4a1');base.addColorStop(.31,'#ffcf54');base.addColorStop(.68,'#ff963c');base.addColorStop(1,'#ff4965');
  circle(p,0,0,113,'#402354');circle(p,0,0,109,base);
  p.save();p.beginPath();p.arc(0,0,108,0,TAU);p.clip();
  path(p,'M-100 10Q-49 95 45 67Q98 53 106-36L115 116H-110Z','#fd5b534a');
  path(p,'M-108 5Q-113-95-16-107Q-96-75-108 5Z','#fff4c170');
  path(p,'M45 90Q92 67 102 18',null,'#ffb85587',6);
  [[-81,-40,4],[-88,-22,2],[-66,-37,2.4],[67,-52,3],[79,-38,2],[78,16,4],[-47,72,3],[-26,79,2],[64,-69,2]].forEach(([x,y,r])=>circle(p,x,y,r,'#da602957'));
  oval(p,-56,-68,24,8,'#fff8cebe',-.49);oval(p,-28,-82,5.5,4,'#fff8cece',-.26);
  p.restore();
  path(p,'M1-99Q6-135 57-142Q53-101 1-99Z','#53e7a1','#272152',5);
  path(p,'M7-102Q35-109 52-136Q45-104 7-102Z','#19987d');
  path(p,'M5-100Q19-118 42-129',null,'#fff7bd95',3);
  path(p,'M-1-99Q-14-104-30-128Q-3-130 7-105Z','#85f091','#272152',4);
  path(p,'M-1-95Q0-110 3-117',null,'#644350',6);
  p.beginPath();p.ellipse(0,3,148,37,0,0,Math.PI);line(p,'#772f5f',19);line(p,'#ff8561',14);
  p.beginPath();p.ellipse(0,0,148,37,0,0,Math.PI);line(p,'#ffc66e',12);
  p.beginPath();p.ellipse(0,-4,148,37,0,.09,Math.PI-.1);line(p,'#fff3ac',4);
  circle(p,116,22,6,'#fff5d4');
  p.rotate(.22);shine(p,123,-68,13,'#fff8bf');shine(p,-127,65,9,'#ffbded');
  planet=layer;
 }
 function citrus(t){
  g.save();g.translate(C,C+(reduced?0:Math.sin(t*1.9)*3));
  g.drawImage(planet,-185,-185,370,370);
  g.rotate(-.105);
  const blink=!reduced&&t%4.8>4.64;
  for(const flip of [-1,1]){
   let x=flip*37;
   oval(g,x*1.36,-3,13,6.8,'#f84d5893',-.09);
   if(blink||smile>10){
    g.beginPath();g.moveTo(x-8,-18);g.quadraticCurveTo(x,-29,x+8,-18);line(g,ink,5.5);
   }else{
    oval(g,x,-19,7.4,11,ink);circle(g,x+1,-23,2.5,cream);
   }
  }
  if(flash>2)oval(g,0,-2,5,9,ink);
  else if(smile>8){
   path(g,'M-13-7Q0-2 13-7C14 16-13 16-13-7Z',ink);
   oval(g,1,5,6.5,2.8,'#ff7482');
  }else path(g,'M-12-6Q-1 7 12-6',null,ink,5);
  g.restore();
 }

 function ring(r,active,t){
  g.save();g.translate(C,C);
  const circlePath=()=>{g.beginPath();g.arc(0,0,r,0,TAU)};
  circlePath();line(g,'#100d3080',39);line(g,active?'#3885a549':'#8378e22b',31);
  for(const off of [-15.5,15.5]){
   g.beginPath();g.arc(0,0,r+off,0,TAU);line(g,active?'#74e8e36e':'#beb4fa50',1.7);
  }
  circlePath();g.setLineDash([4,13]);g.lineDashOffset=reduced?0:-t*10;
  line(g,active?'#92f5ff9e':'#c9b7ff89',2.5);g.setLineDash([]);
  for(let i=0;i<6;i++){
   g.save();g.rotate(i*TAU/6+Math.PI/3);g.translate(r,0);
   path(g,'M-5-3L0 3L5-3',null,active?'#79e2e2b8':'#b29affaa',3.3);
   g.restore();
  }
  g.restore();
 }
 function star(x,y,t,front,scale){
  g.save();g.translate(x,y);g.scale(scale,scale);
  if(!reduced)g.rotate(Math.sin(t*3)*.14);
  glow(g,0,0,front?50:39,'#ffc34770','#ffb71200');
  if(front){
   g.beginPath();g.arc(0,0,27+(reduced?0:2*Math.sin(t*4)),0,TAU);line(g,'#ffe79566',1.8);
  }
  const outline='M-3-18Q0-24 3-18L8-9L18-7Q25-6 20-1L13 6L15 16Q16 23 10 20L0 15L-10 20Q-16 23-15 16L-13 6L-20-1Q-25-6-18-7L-8-9Z';
  g.translate(0,1.4);path(g,outline,'#ed8535','#271940',6);
  g.translate(0,-3.5);
  const grad=g.createLinearGradient(0,-20,0,21);
  grad.addColorStop(0,'#fff7ae');grad.addColorStop(.53,'#ffe65c');grad.addColorStop(1,'#ffb929');
  path(g,outline,grad,'#ffed83',1.5);
  path(g,'M-15-3L-6-5L-2-13',null,'#fffbd8',3);
  shine(g,7,5,4.5,'#fffac4');
  g.restore();
 }
 function thorn(x,y,t,scale){
  g.save();g.translate(x,y);g.scale(scale,scale);
  glow(g,0,0,42,'#fb407f70','#fa206400');
  g.save();if(!reduced)g.rotate(t*.5);
  g.beginPath();
  for(let i=0;i<16;i++){
   let a=TAU*i/16,rr=i%2===0?24:14.5;
   g.lineTo(rr*Math.cos(a),rr*Math.sin(a));
  }
  g.closePath();line(g,'#281638',6);line(g,'#ff829d',2);g.fillStyle='#ff497b';g.fill();
  circle(g,0,1,14.2,'#be285e');circle(g,0,-1,13.6,'#ff6484');g.restore();
  path(g,'M-8-4L-3-1M8-4L3-1',null,ink,4.3);
  path(g,'M-3 6Q0 2 3 6',null,ink,2.5);
  g.restore();
 }
 function ship(x,y,a,t){
  g.save();g.translate(x,y);g.rotate(a+Math.PI/2);
  const fuzz=reduced?0:Math.sin(t*28)*3.8;
  glow(g,0,0,67,'#6cfff39e','#13f7f000');
  path(g,'M-17-7Q-38-7 -46 0Q-33 7-17 7Z','#2ef5e5');
  oval(g,-23,0,14+fuzz,5,'#ffed90');
  path(g,'M-9-7Q-12-24-26-23L-21-7M-9 7Q-12 24-26 23L-21 7','#85bfff','#222049',4);
  path(g,'M-17-14C-2-23 22-12 29 0C22 12-2 23-17 14Q-24 0-17-14Z','#75fbe0','#201b45',5);
  path(g,'M-18-8C-10-18 11-17 24-3Q7-11-18-8Z','#edfffa');
  path(g,'M-17 10Q-5 17 20 6Q-6 24-17 10Z','#21b3cb');
  oval(g,3,0,11.5,12.8,'#3c2b61');
  oval(g,5,0,9,10,'#474d99');
  oval(g,8,-3.9,3.6,2.1,'#e1ffff',.36);oval(g,8,3.9,3.6,2.1,'#e1ffff',-.36);
  g.restore();
 }
 function render(t){
  if(!planet)return;
  g.setTransform(px,0,0,px,0,0);
  g.clearRect(0,0,S,S);g.lineJoin='round';g.lineCap='round';
  g.save();
  if(bump>0&&!reduced)g.translate(Math.sin(bump*1.84)*bump*.37,Math.cos(bump*1.1)*bump*.4);
  const calm=mode==='pause'||reduced;
  if(calm)t=0;
  glow(g,C,C,360,'#674eb643','#421e7500');
  ring(R,target===0,t);ring(R+SPAN,target===1,t);
  citrus(t);
  for(let i=v.gate;i<Math.min(36,v.gate+5);i++){
   const q=tracks[i],lane=q.layout&1;
   const scale=i!==v.gate&&i===v.gate+4&&v.gate>0?clamp((3070-q.a+v.angle)/260,.08,1):1;
   const [x,y]=xy(q.a,lane);
   star(x,y,t+i*.64,i===v.gate,scale);
   if(q.layout&2){
    const [u,w]=xy(q.a,1-lane);thorn(u,w,t+i*.7,scale);
   }
  }
  let [x,y,a]=xy(v.angle,v.r/1000);
  const curve=trail.length>1?trail:Array.from({length:25},(_,i)=>xy(v.angle-i*8,v.r/1000));
  for(let i=curve.length-1;i>0;i--){
   const amt=1-i/curve.length;
   g.beginPath();g.moveTo(curve[i][0],curve[i][1]);g.lineTo(curve[i-1][0],curve[i-1][1]);
   line(g,'rgba(69,247,226,'+amt*.72+')',amt*13+.3);
  }
  if(mode==='ready'){
   const pos=xy(132,1);
   g.save();g.translate(pos[0],pos[1]);g.rotate(pos[2]+Math.PI/2);
   g.globalAlpha=.84;
   path(g,'M-6-7L1 0L-6 7M5-7L12 0L5 7',null,teal,3.3);g.restore();
  }
  if(mode==='ready'&&!calm)y+=Math.sin(t*3.1)*2;
  ship(x,y,a,t);
  if(v.streak>=2&&mode==='play'){
   g.save();g.translate(C,C+82);
   g.font='900 17px "Trebuchet MS",system-ui';g.textAlign='center';g.textBaseline='middle';
   oval(g,0,0,41,15.5,'#412052d9');
   g.fillStyle='#fff6bd';g.fillText(v.streak+' in a row',0,0,72);g.restore();
  }
  for(const f of fx){
   g.save();g.translate(f.x,f.y);g.globalAlpha=clamp(f.life/15,0,1);
   if(f.txt){
    g.font='900 24px "Trebuchet MS",system-ui';g.textAlign='center';g.lineWidth=6;
    g.strokeStyle='#29204e';g.strokeText(f.txt,0,0);g.fillStyle=f.col;g.fillText(f.txt,0,0);
   }else{g.rotate(f.spin);shine(g,0,0,f.size,f.col)}
   g.restore();
  }
  if(flash>0&&!reduced){
   g.beginPath();g.arc(C,C,321,0,TAU);line(g,'rgba(255,73,102,'+flash/35+')',4);
  }
  g.restore();
 }
 function resize(){
  dpr=Math.min(window.devicePixelRatio||1,2);
  let w=Math.max(2,Math.round(canvas.getBoundingClientRect().width*dpr));
  px=w/S;canvas.width=canvas.height=w;backdrop();buildPlanet();render(time);
 }
 function frame(now){
  const diff=last?clamp(now-last,0,100):0;
  last=now;
  if(mode!=='pause'){
   time+=diff/1000;
   if(mode==='play'){
    accumulator+=diff;
    while(accumulator>=STEP&&mode==='play'){tick();accumulator-=STEP}
   }
   const k=diff/STEP;
   flash=Math.max(0,flash-k);smile=Math.max(0,smile-k);bump=Math.max(0,bump-k);
   for(const f of fx){f.life-=k;f.x+=f.dx*k;f.y+=f.dy*k;f.spin+=.09*k;if(!f.txt)f.dy+=.065*k}
   fx=fx.filter(f=>f.life>0);
  }
  render(time);
  animId=requestAnimationFrame(frame);
 }
 route();ui();resize();
 window.addEventListener('resize',resize);
 animId=requestAnimationFrame(frame);
})();
