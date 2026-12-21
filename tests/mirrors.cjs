// Local Playwright smoke test of the generated HTML. Supply a browser via BROWSER_EXE.
const {chromium}=require('playwright');
const {pathToFileURL}=require('node:url');
const fs=require('node:fs');
const assert=require('node:assert/strict');
const {resolve}=require('node:path');
(async()=>{
  const browser=await chromium.launch({headless:true,executablePath:process.env.BROWSER_EXE});
  try {
    const page=await browser.newPage({viewport:{width:1320,height:960}});
    const problems=[];
    page.on('pageerror',e=>problems.push(e.message));
    await page.goto(pathToFileURL(resolve(process.argv[2])).href);
    const result=await page.evaluate(()=>{
        const output=[];
        const read=id=>document.getElementById(id).textContent;
        const click=id=>document.getElementById(id).click();
        for(let i=0;i<6;i++)for(let j=0;j<6;j++){
            document.querySelectorAll('#first button')[i].click();
            document.querySelectorAll('#second button')[j].click();
            if(document.getElementById('mirror').disabled){output.push(null);continue;}
            const row=[read('number'),read('pair'),read('bits')];
            click('mirror');
            row.push(read('number'),read('pair'),read('bits'));
            click('mirror');
            if(read('number')!==row[0])throw Error('mirror twice');
            for(const b of document.querySelectorAll('#bits button')){
                b.click();
                if(!read('status').includes('Detected'))throw Error('one bit');
                b.click();
            }
            click('two');
            if(!read('explain').includes('two flips is '+row[0]+'.'))throw Error('two bits');
            click('six');
            if(!read('status').includes('Undetected') || !read('changes').startsWith('6 '))throw Error('six bits');
            click('reset');
            output.push(row);
        }
        return output;
    });
    const names=['−0','−-0','0','+.0','+0','++0'];
    const rows=fs.readFileSync('data/vocabulary.csv','utf8').trim().split(/\r?\n/).slice(1).map(x=>x.split(','));
    const expected=Array(36).fill(null);
    for(const r of rows){
        const i=names.indexOf(r[2]),j=names.indexOf(r[3]);
        const m=rows[31-Number(r[0])];
        expected[i*6+j]=[r[0],r[2]+' '+r[3],r[9],m[0],m[2]+' '+m[3],m[9]];
    }
    assert.deepEqual(result,expected);
    await page.reload();
    for(const width of [1320,860,390,320]){
        await page.setViewportSize({width,height:960});
        assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
        const issues=await page.evaluate(()=>Array.from(document.querySelectorAll('button')).filter(b=>b.scrollWidth>b.clientWidth+1).map(b=>b.textContent));
        assert.deepEqual(issues,[]);
        if(process.env.SCREEN_DIR && [1320,390].includes(width))
            await page.screenshot({path:resolve(process.env.SCREEN_DIR,'lab-'+width+'.png'),fullPage:true,animations:'disabled'});
    }
    assert.deepEqual(problems,[]);
    console.log('36 pairs, 448 one-bit changes, 32 recoveries, 32 six-bit misses and four widths passed');
  }finally{await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1;});
