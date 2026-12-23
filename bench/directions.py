"""Paired CPU timings. Both binaries receive identical ZMath programs.

python bench/directions.py path/to/previous path/to/candidate --csv samples.csv
"""
import argparse
import csv
import json
import platform
from pathlib import Path
import random
import statistics
import subprocess
import sys
from time import perf_counter_ns

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "bindings/python"))
from zmath_code import ZMath


PAIR = """fn main(seed: i64) -> i64:
    let sum = 0
    for i in range(120000):
        let v = (i * 13 + seed) & 31
        let w = z5(v)
        let rebuilt = pair(first(w), second(w))
        sum += value5(rebuilt)
    return sum
"""


def sample(width, shots, mode):
    if mode == "bell":
        gates = "    h(0)\n    cx(0,1)"
    elif mode == "uniform":
        gates = f"    for i in range({width}):\n        h(i)"
    else:
        gates = f"    for i in range({width}):\n        ry(i,0.4+f64(i)/13.0)"
    # Compare every histogram bin, including the zero bins. The timed
    # interval includes compilation, VM, serialization and host parsing.
    return f"""fn main(seed: i64) -> i64:
    qinit({width})
{gates}
    let hst = qsample({shots},seed)
    let sum = 0
    for i in range(len(hst)):
        print(hst[i])
        sum += hst[i]
    return sum
"""


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("previous", type=Path)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("--pairs", type=int, default=20)
    parser.add_argument("--csv", type=Path, required=True)
    opts = parser.parse_args()
    if opts.pairs < 2 or opts.pairs % 2:
        parser.error("--pairs must be even and >= 2")
    programs = {"pair-120k": (PAIR, 120000 * 31 // 2)}
    for width, shots, mode in [(2, 500000, "bell"), (5, 100000, "uniform"),
                              (9, 500000, "weighted"), (14, 500000, "uniform")]:
        programs[f"{mode}-{width}q-{shots}"] = sample(width, shots, mode), shots
    old, new = (p.resolve(strict=True) for p in (opts.previous, opts.candidate))
    for exe, updated in ((old, False), (new, True)):
        spec = json.loads(subprocess.check_output([exe, "spec"]))
        if ("zinner" in spec["builtins"]) != updated:
            parser.error("use a clean previous build followed by the directions build")
    print(platform.platform(), platform.machine())
    for exe in (old, new):
        print(subprocess.check_output([exe, "version"], text=True).strip())
    rng = random.Random(323)
    timings = {key: [[], []] for key in programs}
    with ZMath(old) as a, ZMath(new) as b, opts.csv.open("x", newline="") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(["task", "pair", "seed", "first", "previous_ns", "candidate_ns"])
        for trial in range(-2, opts.pairs):
            order = list(programs)
            rng.shuffle(order)
            for name in order:
                code, expected = programs[name]
                seed = rng.randrange(1, 1 << 30)
                result, times = [None, None], [None, None]
                first = trial % 2
                for i in (first, 1-first):
                    start = perf_counter_ns()
                    result[i] = (a, b)[i].request(code, seed)
                    times[i] = perf_counter_ns() - start
                if result[0] != result[1] or result[0]["value"] != expected:
                    raise RuntimeError(f"output or budget mismatch in {name} seed {seed}")
                if trial >= 0:
                    writer.writerow([name, trial, seed, ("previous","candidate")[first], *times])
                    for i in (0,1):
                        timings[name][i].append(times[i])
            f.flush()
    for task, (before, after) in timings.items():
        old_ns, new_ns = map(statistics.median, (before, after))
        rng = random.Random(913)
        ratios = []
        for _ in range(5000):
            pick = rng.choices(range(opts.pairs), k=opts.pairs)
            ratios.append(statistics.median(before[i] for i in pick) /
                          statistics.median(after[i] for i in pick))
        ratios.sort()
        print(task, json.dumps(dict(previous_ms=round(old_ns/1e6, 4),
                                    candidate_ms=round(new_ns/1e6, 4),
                                    ratio=round(old_ns/new_ns, 3),
                                    interval=[round(ratios[i],3) for i in (124,4874)],
                                    wins=sum(y < x for x, y in zip(before, after)))))


if __name__ == "__main__":
    main()
