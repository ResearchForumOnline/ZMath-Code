// Optional Studio regression. Playwright launches a fresh headless Chromium
// profile. Only the embedded Studio route and its in-memory Go handler respond.
'use strict'
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const fs = require('node:fs/promises')
const lines = require('node:readline').createInterface({input:process.stdin})[Symbol.asyncIterator]()
const origin='http://127.0.0.1:48912'
const trace=(...args)=>process.stderr.write(args.join(' ')+'\n')
let queue=Promise.resolve()
async function reply(req){
  const previous=queue
  let done
  queue=new Promise(resolve=>{done=resolve})
  await previous
  try{
    process.stdout.write(JSON.stringify(req)+'\n')
    const {value}=await lines.next()
    return JSON.parse(value)
  }finally{done()}
}
async function main(){
 const browser=await chromium.launch({
   executablePath:process.env.ZMATH_HEADLESS_BROWSER,
   headless:true, args:['--disable-background-networking','--disable-component-update',
     '--disable-sync','--no-first-run','--no-pings','--disable-webgl','--disable-gpu',
     '--host-resolver-rules=MAP * ~NOTFOUND','--mute-audio']
 })
 try{
  const context=await browser.newContext({offline:true,acceptDownloads:true,
      viewport:{width:1180,height:780}, reducedMotion:'reduce'})
  const page=await context.newPage()
  const errors=[],unexpected=[]
  const tally={}
  page.on('pageerror',e=>errors.push(String(e)))
  page.on('console',m=>{if(['warning','error'].includes(m.type()))trace('Browser:',m.text().slice(0,240))})
  page.setDefaultTimeout(7000)
  await context.route('**/*',async route=>{
    const req=route.request()
    const here=new URL(req.url())
    if(here.origin!==origin||!['/studio','/api'].includes(here.pathname)){
       unexpected.push(here.pathname);return route.abort()
    }
    const hdr=req.headers()
    const action=req.postDataJSON()?.action||'page'
    tally[action]=(tally[action]||0)+1
    const res=await reply({path:here.pathname,method:req.method(),origin:hdr.origin||'',token:hdr['x-zmath']||'',contentType:hdr['content-type']||'',body:req.postData()||''})
    await route.fulfill({status:res.status,headers:res.headers,body:Buffer.from(res.data,'base64')})
  })
  const view=page.frameLocator('iframe')
  const pick=async kind=>{
    const btn=page.locator('[data-id="'+kind+'"]')
    if(await btn.count())await btn.click()
    else await page.selectOption('#more',kind)
  }
  const match=async prompt=>{
     await page.fill('#prompt',prompt)
     await page.locator('#intent button').click()
  }
  const download=async (element,timeout=5000)=>{
    const [file]=await Promise.all([page.waitForEvent('download',{timeout}),element.click()])
    return {name:file.suggestedFilename(),bytes:await fs.readFile(await file.path())}
  }
  await page.goto(origin+'/studio')
  await view.locator('body').getByText(/Garden/).first().waitFor()
  trace('Website rendered')
  await match('Make a 3D racing game')
  await page.waitForFunction(()=>document.querySelector('#nativePreview').naturalWidth===640)
  assert.equal(await page.locator('#part option').count(),6)
  const original=await page.inputValue('#code')
  await page.selectOption('#part','game.zm')
  const game=await page.inputValue('#code')
  // Check a full native-length demo, then steer and replay the same input.
  const readTick=()=>page.locator('#readout').getAttribute('data-tick')
  const reached=async n=>page.waitForFunction(n=>document.querySelector('#readout').dataset.tick===String(n),n)
  await page.fill('#tick','4100')
  await page.press('#tick','Tab')
  await reached(4100)
  assert.match(await page.innerText('#readout'),/Finished.+5490 points.+24 pickups/)
  await page.click('#drive')
  await page.keyboard.down('ArrowLeft')
  await page.waitForFunction(()=>Number(document.querySelector('#readout').dataset.x)<0)
  await page.keyboard.up('ArrowLeft')
  await page.keyboard.press('Escape')
  const last=Number(await page.inputValue('#tick'))
  await reached(last)
  const frame=await page.getAttribute('#nativePreview','src')
  assert(last>1&&last<4100)
  await page.click('#watch')
  await page.waitForFunction(()=>document.querySelector('#drive').innerText==='Continue')
  assert.equal(await readTick(),String(last))
  assert.equal(await page.getAttribute('#nativePreview','src'),frame)
  const draft=await download(page.locator('#saveDraft'))
  const data=JSON.parse(draft.bytes)
  assert.equal(data.flight.controls.length,last)
  assert(data.flight.controls.includes(1))
  assert.equal(data.flight.controls[0],4)
  const accept=()=>page.once('dialog',d=>d.accept())
  const openDraft=async (bytes,yes=true)=>{
    if(yes)accept()
    await page.setInputFiles('#draftFile',{name:draft.name,mimeType:'application/json',buffer:bytes})
  }
  accept();await page.click('#demo');await reached(180)
  const before=tally.run
  await openDraft(draft.bytes)
  await page.getByText(/Draft loaded/).waitFor()
  assert.equal(tally.run,before,'Opening a draft must not auto-execute')
  assert.equal(await page.inputValue('#part'),'game.zm')
  await page.click('#run');await reached(last)
  assert.equal(await page.getAttribute('#nativePreview','src'),frame)
  trace('Demo finished with 5490 points; manually steered, paused, replayed and restored tick',last)
  await page.click('#drive')
  const right=page.locator('[data-steer="2"]')
  await right.scrollIntoViewIfNeeded()
  const rect=await right.boundingBox()
  await page.mouse.move(rect.x+rect.width/2,rect.y+rect.height/2)
  await page.mouse.down()
  try{
    await page.waitForFunction(()=>Number(document.querySelector('#readout').dataset.x)>0)
  }finally{await page.mouse.up()}
  await page.evaluate(()=>window.dispatchEvent(new Event('blur')))
  await page.waitForFunction(()=>document.querySelector('#drive').innerText==='Continue')
  trace('On-screen steering and pause on blur verified')
  await page.fill('#code','fn ???\n'+game)
  const sources=await download(page.locator('#sources'))
  assert.equal(sources.name,'my-racer-sources.zip')
  assert(sources.bytes.includes('my-racer/game.zm'))
  assert(!sources.bytes.includes('README.md'))
  const invalid=await download(page.locator('#saveDraft'))
  assert.equal(JSON.parse(invalid.bytes).files['game.zm'],'fn ???\n'+game)
  for(const change of [d=>d.flight.controls[0]=512,d=>d.files['../notes.md']='extra',d=>d.project='constructor']){
    const bad=JSON.parse(draft.bytes)
    change(bad)
    await page.evaluate(()=>{document.querySelector('#status').textContent=''})
    await openDraft(Buffer.from(JSON.stringify(bad)),false)
    await page.getByText(/Draft could not be opened/).waitFor()
    assert.equal(await page.inputValue('#code'),'fn ???\n'+game)
  }
  trace('Saved broken draft and rejected three invalid imports without replacing it')
  await page.selectOption('#part','hud.zm')
  await page.click('#check')
  await page.locator('pre.error').waitFor()
  assert.equal(await page.inputValue('#part'),'game.zm')
  assert.match(await page.locator('pre').innerText(),/game\.zm:1/)
  assert.equal(await page.locator('#code').evaluate(e=>e.value.slice(e.selectionStart,e.selectionEnd)),'fn ???')
  await page.fill('#code',game+'\n# Custom flight\n')
  await page.selectOption('#part','engine.zm')
  assert.equal(await page.inputValue('#code'),original)
  const zip=await download(page.locator('#save'))
  assert.equal(zip.name,'my-racer.zip')
  assert.equal(zip.bytes.readUInt32LE(),0x04034b50)
  const again=await download(page.locator('#save'))
  assert(zip.bytes.equals(again.bytes),'identical projects must produce identical ZIPs')
  trace('Racer ZIP',zip.bytes.length,'bytes, file/line diagnostics and six editable sources')
  await pick('game')
  await view.locator('#action').click()
  assert.equal(await page.getAttribute('iframe','sandbox'),'allow-scripts')
  await view.locator('#pause:not([disabled])').waitFor()
  await view.locator('#pause').click()
  const html=await download(page.locator('#html'))
  assert.equal(html.name,'index.html')
  assert.match(html.bytes.toString('utf8'),/<script>/)
  assert.doesNotMatch(html.bytes.toString('utf8'),/<script\b[^>]+src=/i)
  const offline=await context.newPage()
  offline.on('pageerror',e=>errors.push(String(e)))
  offline.setDefaultTimeout(6000)
  await offline.setContent(html.bytes.toString('utf8'))
  await offline.locator('#action').click()
  await offline.locator('#pause:not([disabled])').waitFor()
  await offline.close()
  trace('Arcade launched, paused, bundled and reopened for offline play, bytes',html.bytes.length)
  await match('Create a 3D design')
  await view.locator('[data-style="1"]').click()
  await view.getByRole('heading',{name:'Bloom'}).waitFor()
  trace('Quarta profile changed')
  assert.equal(await page.getAttribute('iframe','sandbox'),'allow-scripts allow-downloads')
  assert.equal(await view.locator('body').evaluate(()=>window.origin),'null')
  for(const format of ['obj','stl']){
    await view.locator('#export').click()
    const file=await download(view.locator('#'+format),3000)
    assert(file.name.endsWith('.'+format))
    if(format==='stl'){
      const triangles=file.bytes.readUInt32LE(80)
      assert(triangles>0);assert.equal(file.bytes.length,84+triangles*50)
      trace('STL triangles',triangles)
    }else{
      const obj=file.bytes.toString('utf8')
      assert.match(obj,/^v /m);assert.match(obj,/^f /m)
      trace('OBJ vertices',obj.match(/^v /gm).length)
    }
  }
  await pick('geometry')
  await view.getByText('Go around',{exact:true}).click()
  assert.equal(await view.locator('#x').inputValue(),'704')
  await pick('racer')
  await page.selectOption('#part','game.zm')
  assert.match(await page.inputValue('#code'),/# Custom flight/)
  for(const width of [390,320]){
    await page.setViewportSize({width,height:790})
    const overflow=await page.evaluate(()=>document.documentElement.scrollWidth-window.innerWidth)
    trace('Racer at',width,'px, overflow',overflow,'px')
    assert.equal(overflow,0)
  }
  await page.setViewportSize({width:1180,height:780})
  await match('V14 inference')
  await page.getByText(/Generated block.h/).waitFor()
  await match('BF16')
  await page.getByText(/Generated views.h/).waitFor()
  await match('Win32 panel')
  await page.getByText(/Generated panel.h/).waitFor()
  trace('V14, BF16 and Win32 starter selection and header generation')
  assert.deepEqual(errors,[])
  assert.deepEqual(unexpected,[])
  trace('Requests handled in memory:',JSON.stringify(tally))
 }finally{await browser.close()}
}
main().then(()=>process.exit(0)).catch(e=>{trace(e.stack||String(e));process.exit(1)})
