"""Produce an exact-time CSV from the nine committed workflow archives."""
from pathlib import Path
import csv,hashlib,json,statistics as st,zipfile
root=Path(__file__).resolve().parent/'results/hosted'
raw=root/'raw'
names=['Distance','Mirrors','Center','Invalid','Dot']
table=[]
for a in json.loads((raw/'artifacts.json').read_text(encoding='utf-8-sig')):
    path=raw/(str(a['id'])+'.zip')
    assert 'sha256:'+hashlib.sha256(path.read_bytes()).hexdigest()==a['digest']
    with zipfile.ZipFile(path)as f:
        host=json.loads(f.read('host.json'))
        for mode in ['batch','latency']:
            data=json.loads(f.read('host-'+mode+'.json'))
            for i,name in enumerate(names,1):
                obs=[k['ms'] for k in data if k['task']==i]
                times=[st.median(k[n] for k in obs) for n in ['ZMath','C','C++','Rust']]
                ratios=[st.median(k[n]/k['ZMath'] for k in obs) for n in ['C','C++','Rust']]
                saving=100-100*times[0]/min(times[1:])
                table.append([a['run_id'],host['os'],host['arch'],mode,name,len(obs),*times,
                              round(saving,5),*[round(k,6) for k in ratios]])
assert len(table)==90
with (root/'medians.csv').open('w',encoding='utf8',newline='')as file:
    writer=csv.writer(file,lineterminator='\n')
    writer.writerow(['run_id','os','arch','mode','task','paired_trials','ZMath_ms','C_ms','C++_ms','Rust_ms',
                     'percent_time_saved_against_fastest_control_median','median_pair_C_over_ZMath',
                     'median_pair_Cpp_over_ZMath','median_pair_Rust_over_ZMath'])
    writer.writerows(sorted(table))
for run in sorted({row[0] for row in table}):
    savings=[row[10] for row in table if row[0]==run and row[3]=='batch']
    print(run,len(savings),min(savings),max(savings))
