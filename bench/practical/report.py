"""Render the audited timings as a self-contained, filterable HTML report."""
import csv
from audit import DEST, HOSTS, MODES, TASKS, REFS

rows=list(csv.DictReader((DEST/'comparisons.csv').open()))
rounds=sorted(set(r['round'] for r in rows))
assert rounds==[f'{i+1:02d}' for i in range(len(rounds))] and len(rows)==90*len(rounds)
latest=rounds[-1]
labels=['Scalar byte loops','Comparison masks','Vector reductions','Block CSV reader','Fixed spans',
        'Sparse sums and decimal pairs','Wide masks and span charging']
assert len(labels)>=len(rounds)
titles=['32 requests per launch','One request per launch']
def pick(**kw):
    return [r for r in rows if all(r[k]==v for k,v in kw.items())]
def stats(a):
    return sum(int(r['win']) for r in a),sum(float(r['low'])>1 and int(r['win']) for r in a)
def badge(a):
    w,c=stats(a)
    return f'<strong>{w}<small> / {len(a)}</small></strong><span>{c} wins with interval above 1×</span>'

htmls=['''<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>ZMath Code · Five practical file tasks</title>
<style>
*{box-sizing:border-box}body{font:16px/1.55 system-ui,sans-serif;margin:0;color:#192841;background:#f0f3f6}
main{max-width:1090px;margin:auto;padding:28px 24px 70px}header{background:#101e33;color:#eef5fc;border-radius:16px;padding:clamp(20px,4vw,42px)}
header p{color:#bfd0e3;max-width:73ch}h1{line-height:1.04;letter-spacing:-.045em;font-size:clamp(34px,5vw,55px);margin:15px 0}
h2{letter-spacing:-.025em;font-size:25px;margin:30px 0 9px}h3{margin:0 0 5px;font-size:18px}
.eyebrow{color:#67e6d2;font-size:12px;letter-spacing:.15em;font-weight:750}strong,small,span{font-variant-numeric:tabular-nums}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:14px;margin-top:26px}.score{border-left:2px solid #54dac6;padding:0 15px}
.score strong{display:block;font-size:40px;line-height:1.4}.score small{font-size:22px;color:#b5cbe0}.score span{display:block;font-size:14px;color:#cfdbe8}
section,details{background:white;border:1px solid #d6dfe7;border-radius:12px;margin:10px 0;overflow:hidden}section{padding:18px 23px}
summary{padding:16px 20px;cursor:pointer;font-weight:690;display:list-item}summary:hover,summary:focus{background:#eef7f9}summary span{float:right;font-size:14px}
table{font-variant-numeric:tabular-nums;border-collapse:collapse;width:100%;white-space:nowrap;font-size:14px}th,td{padding:10px 14px;text-align:right;border-bottom:1px solid #e1e7ed}
th{color:#50657c;background:#f7f9fb;font-size:12px;letter-spacing:.025em}td:first-child,th:first-child{text-align:left}tr:last-child td{border:0}
.scroll{overflow-x:auto;background:white;border-radius:10px}td small{display:block;color:#536378;font-size:11px}
.note{font-size:14px;color:#495d73}a{color:#075c9c}p{margin:8px 0 14px}.w{color:#066854;background:#edf9f4}.l{color:#933b16;background:#fff1e6}
.num{font-weight:700}b{font-weight:680}.tab{display:inline-block;margin:2px 3px 6px 0;position:relative}
.tab input{position:absolute;opacity:0}.tab label{display:inline-block;background:#fff;padding:8px 16px;border:1px solid #d7e0e9;border-radius:8px;cursor:pointer;font-size:14px;font-weight:600}
.tab input:focus-visible+label{outline:3px solid #3288c8}.tab input:checked+label{background:#164664;color:white;border-color:#164664}
summary small{color:#617088;font-weight:400}.set{margin-top:12px}
@supports selector(:has(*)){.set{display:none}
''']
for r in rounds:
    for m in MODES:
        htmls.append('main:has(#r'+r+':checked):has(#'+m+':checked) .r'+r+'.'+m+'{display:block}\n')
htmls.append('''}
@media(max-width:600px){main{padding:12px}th,td{padding:9px 10px}section{padding:15px}summary{padding:13px}summary small{display:none}}
@media print{.tab{display:none}main{padding:0}.set{display:none!important}.r05.set{display:block!important}.scroll{overflow:visible}table{font-size:11px}section,details{break-inside:avoid}}
</style><body><main>
<header><div class="eyebrow">ZMATH CODE &nbsp; / &nbsp; ENGINEERING RESULTS &nbsp; / &nbsp; 21 DEC 2026</div>
<h1>Five practical file tasks</h1>
<p>How often did ZMath finish first against each C, C++ and Rust implementation? The final candidate ran on Windows x64, Linux x64 and macOS Arm64. Each mode has 45 head-to-head comparisons.</p><div class="grid">''')
for m,caption in zip(MODES,titles):
    htmls.append(f'<div class="score">{caption}{badge(pick(round=latest,mode=m))}</div>')
htmls.append('''</div></header>
<h2>Original five rounds and follow-up</h2>
<p class="note">Round 05 closed the first study. Subsequent candidates target the remaining losses using the same protocol. This is optimization on known inputs. Hosts can differ between rounds.</p>
<p class="note">A win requires a smaller median time per request. Every row uses the full three-host run for that candidate. Click a round number for the original jobs.</p>
<div class="scroll"><table><thead><tr><th>Candidate</th><th>Batch wins</th><th>Single wins</th><th>Batch wins, interval above 1×</th><th>Single wins, interval above 1×</th></tr></thead><tbody>''')
for r,label in zip(rounds,labels):
    q=pick(round=r)
    b,s=[stats(pick(round=r,mode=m)) for m in MODES]
    htmls.append(f'<tr><td><a href="https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/{q[0]["run"]}">{r}</a> &nbsp;{label}</td><td>{b[0]}/45</td><td>{s[0]}/45</td><td>{b[1]}</td><td>{s[1]}</td></tr>')
htmls.append('''</tbody></table></div>
<h2>Inspect a comparison</h2>
<p class="note">Choose a round and launch mode. Times are median milliseconds per request. The ratio divides the control median by the ZMath median. Green means ZMath took less time. Orange means the control took less time or tied. A dot next to a ratio marks a ZMath win whose paired interval lies entirely above 1×.</p>''')
def tab(name,k,caption,default):
    htmls.append(f'<div class="tab"><input type="radio" name="{name}" id="{k}" {"checked" if default else ""}><label for="{k}">{caption}</label></div>')
for r in rounds: tab('round','r'+r,'Round '+r,r==latest)
htmls.append('<br>')
for m,label in zip(MODES,titles):tab('mode',m,label,m=='batch')
for r,label in zip(rounds,labels):
    for m,cap in zip(MODES,titles):
        htmls.append(f'<div class="set r{r} {m}"><p class="note">{r} &nbsp;·&nbsp; {label} &nbsp; / &nbsp; {cap}</p>')
        for h in HOSTS:
            group=pick(round=r,mode=m,host=h)
            wins,clear=stats(group)
            htmls.append(f'<details open><summary>{h} &nbsp; <small>{clear} wins with interval above 1×</small><span>{wins} / 15</span></summary>')
            htmls.append('<div class="scroll"><table><thead><tr><th>Task</th><th>ZMath (ms)</th><th>C (ms)</th><th>C++ (ms)</th><th>Rust (ms)</th><th>Wins</th></tr></thead><tbody>')
            for task in TASKS:
                g=[a for a in group if a['task']==task]
                assert len(g)==3 and [a['control'] for a in g]==list(REFS)
                htmls.append(f'<tr><td>{task}</td><td class="num">{float(g[0]["zmath_ms"]):.6f}</td>')
                for a in g:
                    win=int(a['win'])
                    dot=' •' if win and float(a['low'])>1 else ''
                    tip=f'Paired median {a["paired_ratio"]}, 95% interval [{a["low"]}, {a["high"]}], faster on {a["paired_wins"]}/{a["trials"]} pairs'
                    htmls.append(f'<td class="{"w" if win else "l"}" title="{tip}">{float(a["control_ms"]):.6f}<small>{float(a["median_ratio"]):.4f}×{dot}</small></td>')
                htmls.append(f'<td>{stats(g)[0]}/3</td></tr>')
            htmls.append('</tbody></table></div></details>')
        htmls.append('</div>')
htmls.append('''<section><h3>How to read the results</h3>
<p>Every candidate uses 31 batches of 32 requests and 101 single launches per task per host. The clock includes process startup, opening and reading files, computation, printing and exit. A separate Python calculation checks every answer. Each timed request reads 450,000–550,000 bytes.</p>
<p>Hover over a control to see the median of paired ratios, its 95% bootstrap interval and the number of faster pairs. That analysis uses 5,000 resamples of whole launches. It is descriptive, without multiple-comparison correction. Startup and host variation matter especially for small differences.</p>
<p>The C and C++ programs compile the same source separately. Rust is an independent implementation. ZMath emits C17 and uses explicit vector operations on supported processors. The benchmark was tuned on these inputs. A result here cannot establish universal language rankings or a speed gain from the six-symbol encoding itself.</p>
<p>The tasks cover literal HTML search, two numeric CSV fields, a Sobel calculation on one image channel, changed-run sizing between two executables and a moving maximum on <a href="https://doi.org/10.24432/C58K54">UCI electricity readings</a>. The source archive includes credits, preparation and statistical scripts.</p>
<a href="https://github.com/ResearchForumOnline/ZMath-Code/tree/bench/practical-01/bench/practical">Source, protocol and raw evidence ↗</a>
</section></main></body></html>''')
(DEST/'report.html').write_text('\n'.join(htmls).replace('.r05.set{','.r'+latest+'.set{')+'\n',encoding='utf-8',newline='\n')
print('Rendered',len(rows),'comparisons')
