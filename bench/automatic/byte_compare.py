"""Unscored VM reductions. Use the same randomized pairing as the automatic tests."""
from pathlib import Path
import sys
import compare

if __name__ == '__main__':
    compare.probe = Path(__file__).with_name('byte-probe.go.txt')
    compare.run(Path(sys.argv[1]).resolve(), *map(int, sys.argv[2:]))
