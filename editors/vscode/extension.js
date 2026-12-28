// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
'use strict';
const vscode = require('vscode');
const child = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');

function executable() {
    const configured = vscode.workspace.getConfiguration('zmath').get('executable', '');
    const win = process.platform === 'win32';
    const name = win ? 'zmath.exe' : 'zmath';
    const candidates = configured ? [configured] : (process.env.PATH || '').split(path.delimiter)
        .filter(path.isAbsolute).map(dir => path.join(dir, name));
    for (const file of candidates) {
        if (!path.isAbsolute(file) || (win && !file.toLowerCase().endsWith('.exe'))) continue;
        try {
            fs.accessSync(file, fs.constants.X_OK);
            if (fs.statSync(file).isFile()) return file;
        } catch {}
    }
    throw new Error('Install ZMath Code 0.1.14 or set zmath.executable to its absolute path.');
}
const isZM = doc => doc.languageId === 'zmath' && doc.uri.scheme === 'file';
const describe = d => ({uri:d.uri.toString(), version:d.version, languageId:'zmath'});
const pos = p => new vscode.Position(p.line, p.character);
const range = r => new vscode.Range(pos(r.start), pos(r.end));

class Client {
    constructor(diags) {
        this.diags = diags;
        this.id = 0;
        this.pending = new Map();
        this.data = Buffer.alloc(0);
        this.proc = child.spawn(executable(), ['lsp'], {shell:false, windowsHide:true});
        this.proc.stderr.on('data', data => console.error('ZMath Code', String(data)));
        this.proc.on('error', () => this.dispose());
        this.proc.stdin.on('error', () => this.dispose());
        this.proc.on('exit', () => this.dispose());
        this.proc.stdout.on('data', data => {
            try { this.receive(data); } catch (err) { console.error(err); this.dispose(); }
        });
        this.ready = this.request('initialize', {
            processId:process.pid, capabilities:{}, rootUri:null
        }).then(result => {
            if (!result || this.closed) {
                if (!this.closed) this.dispose();
                return;
            }
            this.notify('initialized', {});
            this.started = true;
            for (const doc of vscode.workspace.textDocuments.filter(isZM)) this.open(doc);
        });
    }
    dispose() {
        if (this.closed) return;
        this.closed = true;
        this.started = false;
        for (const done of this.pending.values()) done(null);
        this.pending.clear();
        this.diags.clear();
        this.proc.kill();
    }
    send(obj) {
        if (this.closed) return;
        const body = Buffer.from(JSON.stringify({jsonrpc:'2.0', ...obj}));
        this.proc.stdin.write('Content-Length: '+body.length+'\r\n\r\n');
        this.proc.stdin.write(body);
    }
    notify(method,params) { this.send({method,params}); }
    request(method,params) {
        if (this.closed) return Promise.resolve(null);
        const id = ++this.id;
        return new Promise(resolve => {
            const timer = setTimeout(() => { this.pending.delete(id); resolve(null); }, 15000);
            this.pending.set(id, value => {clearTimeout(timer); resolve(value);});
            this.send({id,method,params});
        });
    }
    receive(chunk) {
        if (this.closed) return;
        this.data = Buffer.concat([this.data,chunk]);
        while (true) {
            const end = this.data.indexOf('\r\n\r\n');
            if (end < 0) {
                if (this.data.length > 8192) throw new Error('Oversized LSP header');
                return;
            }
            const match = this.data.subarray(0,end).toString().match(/Content-Length:\s*(\d+)/i);
            if (!match || +match[1] > 8*1024*1024) throw new Error('Invalid LSP frame');
            const size = end+4+Number(match[1]);
            if (this.data.length < size) return;
            const msg = JSON.parse(this.data.subarray(end+4,size).toString('utf8'));
            this.data = this.data.subarray(size);
            if (msg.method === 'textDocument/publishDiagnostics') {
                const uri = vscode.Uri.parse(msg.params.uri);
                this.diags.set(uri,msg.params.diagnostics.map(d => {
                    const diag = new vscode.Diagnostic(range(d.range),d.message,d.severity-1);
                    diag.source = 'ZMath Code';
                    return diag;
                }));
            } else if (this.pending.has(msg.id)) {
                this.pending.get(msg.id)(msg.result);
                this.pending.delete(msg.id);
            }
        }
    }
    open(doc) {
        if (this.started && isZM(doc)) this.notify('textDocument/didOpen', {
            textDocument:{...describe(doc),text:doc.getText()}
        });
    }
    change(doc) {
        if (this.started && isZM(doc)) this.notify('textDocument/didChange', {
            textDocument:describe(doc),contentChanges:[{text:doc.getText()}]
        });
    }
    close(doc) {
        if (this.started && isZM(doc)) this.notify('textDocument/didClose', {textDocument:describe(doc)});
    }
    async query(what,doc,p) {
        await this.ready;
        return this.request('textDocument/'+what,{
            textDocument:describe(doc),position:p && {line:p.line,character:p.character}
        });
    }
}

async function run(command) {
    const doc = vscode.window.activeTextEditor?.document;
    if (!doc || !isZM(doc) || !vscode.workspace.isTrusted) return;
    if (doc.isDirty && !await doc.save()) return;
    const args = [command, doc.fileName];
    if (command !== 'check' && /\bmain\s*\(\s*[A-Za-z_]/.test(doc.getText())) {
        const values = await vscode.window.showInputBox({prompt:'Enter numeric inputs separated by spaces'});
        if (values === undefined) return;
        if (values.trim()) args.push(...values.trim().split(/\s+/));
    }
    const proc = new vscode.ProcessExecution(executable(), args, {cwd:path.dirname(doc.fileName)});
    const task = new vscode.Task({type:'zmath',command,file:doc.fileName},
        vscode.workspace.getWorkspaceFolder(doc.uri) || vscode.TaskScope.Global, command, 'ZMath Code', proc);
    task.presentationOptions = {focus:true,reveal:vscode.TaskRevealKind.Always,clear:true};
    await vscode.tasks.executeTask(task);
}

function activate(context) {
    if (!vscode.workspace.isTrusted) return;
    const {commands,languages,workspace} = vscode;
    const selector = {language:'zmath',scheme:'file'};
    const diag = languages.createDiagnosticCollection('zmath');
    let client;
    function restart() {
        client?.dispose();
        try {client = new Client(diag);}
        catch (err) {vscode.window.showErrorMessage(err.message);}
    }
    restart();
    context.subscriptions.push({dispose:() => client?.dispose()}, diag,
        commands.registerCommand('zmath.restart',restart),
        workspace.onDidOpenTextDocument(d => client?.open(d)),
        workspace.onDidChangeTextDocument(e => client?.change(e.document)),
        workspace.onDidCloseTextDocument(d => client?.close(d)),
        workspace.onDidChangeConfiguration(e => {if(e.affectsConfiguration('zmath.executable')) restart();}),
        languages.registerCompletionItemProvider(selector,{
            async provideCompletionItems(d,p) {
                const result = await client?.query('completion',d,p);
                return (result || []).map(x => {
                    const item = new vscode.CompletionItem(x.label, x.kind === 3 ?
                        vscode.CompletionItemKind.Function : vscode.CompletionItemKind.Keyword);
                    item.detail=x.detail;
                    return item;
                });
            }
        }),
        languages.registerHoverProvider(selector,{
            async provideHover(d,p) {
                const r = await client?.query('hover',d,p);
                if (r) return new vscode.Hover(new vscode.MarkdownString().appendCodeblock(r.contents.value,'zmath'));
            }
        }),
        languages.registerDefinitionProvider(selector,{
            async provideDefinition(d,p) {
                const r = await client?.query('definition',d,p);
                if (r) return new vscode.Location(d.uri,range(r.range));
            }
        }),
        languages.registerDocumentSymbolProvider(selector,{
            async provideDocumentSymbols(d) {
                const r = await client?.query('documentSymbol',d);
                return (r || []).map(x => new vscode.DocumentSymbol(x.name,x.detail,
                    vscode.SymbolKind.Function,range(x.range),range(x.selectionRange)));
            }
        })
    );
    for (const command of ['run','check','debug','profile']) {
        context.subscriptions.push(commands.registerCommand('zmath.'+command,async () => {
            try {await run(command);} catch (err) {vscode.window.showErrorMessage(err.message);}
        }));
    }
}
module.exports = {activate};
