"""Replay the supplementary diagnostics without changing the scored comparison."""
from pathlib import Path
from statistics import median
import csv
import hashlib
import json
import math
import zipfile

HERE = Path(__file__).resolve().parent


def archives(folder, member):
    manifest = json.loads((folder / 'artifacts.json').read_bytes())
    assert len(manifest) == 3 and len({x['run_id'] for x in manifest}) == 1
    assert len({x['name'] for x in manifest}) == 3
    for entry in manifest:
        path = folder / (str(entry['id']) + '.zip')
        data = path.read_bytes()
        assert len(data) == entry['size']
        assert 'sha256:' + hashlib.sha256(data).hexdigest() == entry['digest']
        with zipfile.ZipFile(path) as bundle:
            assert bundle.testzip() is None
            yield json.loads(bundle.read(member))


def check_rows(rows, count, keys):
    assert len(rows) == count
    assert sorted(r['rep'] for r in rows) == list(range(count))
    assert all(set(r['ms']) == set(keys) for r in rows)
    assert all(math.isfinite(v) and v > 0 for r in rows for v in r['ms'].values())


for number in range(40, 45):
    wins = 0
    folder = HERE.parent / 'general/results' / str(number)
    for data in archives(folder, 'host-diagnostic.json'):
        assert len(data) == 55
        for task in range(1, 6):
            rows = [r for r in data if r['task'] == task]
            rivals = ('C', 'C++', 'Rust')
            check_rows(rows, 11, rivals + ('ZMath',))
            elapsed = median(r['ms']['ZMath'] for r in rows)
            wins += sum(elapsed < median(r['ms'][k] for r in rows) for k in rivals)
    print(number, 'warm only', wins, '/45')


for number in (43, 44):
    hosts = set()
    for data in archives(HERE / str(number), 'runner.json'):
        host = data['platform']
        hosts.add(host)
        assert len(data['rows']) == 123
        for task in ('source', 'bytecode', 'simulator'):
            rows = [dict(rep=r['rep'], ms={k: ns/1e6 for k, ns in r['ns'].items()})
                    for r in data['rows'] if r['work'] == task]
            check_rows(rows, 41, ('full', 'runner'))
            full, runner = (median(r['ms'][k] for r in rows) for k in ('full', 'runner'))
            print(number, host, task, f'{full:.4f} -> {runner:.4f} ms')
    assert hosts == {'Windows', 'Linux', 'Darwin'}


with (HERE / 'windows-40-43.csv').open(newline='') as stream:
    io_rows = list(csv.DictReader(stream))
assert len(io_rows) == 155
for task in ('pack', 'unpack', 'source', 'source520k', 'print'):
    rows = [dict(rep=int(r['rep']), ms={k: int(r[k])/1e6 for k in ('prev', 'next')})
            for r in io_rows if r['task'] == task]
    check_rows(rows, 31, ('prev', 'next'))
    old, new = (median(r['ms'][k] for r in rows) for k in ('prev', 'next'))
    wins = sum(r['ms']['next'] < r['ms']['prev'] for r in rows)
    print('Windows', task, f'{old:.4f} -> {new:.4f} ms', wins, '/31')
