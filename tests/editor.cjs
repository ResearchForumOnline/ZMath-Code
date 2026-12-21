// Integration probe. Run by a disposable VS Code extension host on CI.
const vscode = require('vscode');
const assert = require('node:assert/strict');
const wait = n => new Promise(done => setTimeout(done,n));
async function eventually(query,label) {
    for(let n=0;n<60;n++) {
        if(await query()) return;
        await wait(200);
    }
    throw Error('Timed out waiting for '+label);
}
exports.run = async () => {
    const ext = vscode.extensions.getExtension('ResearchForumOnline.zmath-code');
    assert(ext, 'The packaged extension was not installed');
    await ext.activate();
    const file = vscode.Uri.joinPath(vscode.workspace.workspaceFolders[0].uri,'sample.zm');
    const doc = await vscode.workspace.openTextDocument(file);
    const editor = await vscode.window.showTextDocument(doc);
    assert.equal(doc.languageId,'zmath');
    const exec=(method,pos)=>vscode.commands.executeCommand('vscode.execute'+method+'Provider',file,pos);
    const point = new vscode.Position(3,13);
    await eventually(async () => (await exec('Definition',point)).some(x => x.range.start.line===0),'definition');
    assert((await exec('Hover',point)).length>0);
    const completions = await vscode.commands.executeCommand('vscode.executeCompletionItemProvider',file,point);
    assert(completions.items.some(x => (x.label.label || x.label)==='dot8'));
    assert((await vscode.commands.executeCommand('vscode.executeDocumentSymbolProvider',file)).length>=2);
    const source = doc.getText();
    async function replace(text){
        assert(await editor.edit(b => b.replace(new vscode.Range(doc.positionAt(0),doc.positionAt(doc.getText().length)),text)));
    }
    await replace('fn main() -> i64:\n    return unknown_symbol\n');
    const problems=()=>vscode.languages.getDiagnostics(file).filter(x => x.source==='ZMath Code');
    await eventually(() => problems().length>0,'diagnostic');
    await replace(source);
    await eventually(() => problems().length===0,'diagnostic clearing');
    const names=await vscode.commands.getCommands(true);
    for(const action of ['debug','profile','run','check'])assert(names.includes('zmath.'+action));
    const task=new Promise(resolve => {
        const sub=vscode.tasks.onDidEndTaskProcess(e=>{
            if(e.execution.task.name==='run'){sub.dispose();resolve(e.exitCode);}
        });
    });
    await vscode.commands.executeCommand('zmath.run');
    assert.equal(await Promise.race([task,wait(20000).then(()=>-1)]),0);
    console.log('Passed the installed VSIX editor checks and a real Run task.');
};
