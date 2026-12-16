"""Check statement coverage separately for every implementation file."""
import argparse
from pathlib import Path
from collections import defaultdict
import html

p = argparse.ArgumentParser()
p.add_argument('profile')
p.add_argument('--minimum', type=float, default=85)
p.add_argument('--html', required=True)
p.add_argument('--only', nargs='+')
a = p.parse_args()
counts = defaultdict(lambda: [0, 0])
for line in Path(a.profile).read_text().splitlines()[1:]:
    block, statements, hits = line.split()
    name = block.split(':')[0].rsplit('/', 1)[-1]
    n = int(statements)
    counts[name][0] += n
    counts[name][1] += n if int(hits) else 0
expected = {f.name for f in Path(__file__).parent.joinpath('ds').glob('*.go') if not f.name.endswith('_test.go')}
if a.only:
    expected = set(a.only)
    counts = {k:v for k,v in counts.items() if k in expected}
if expected - counts.keys():
    raise SystemExit('Missing coverage: ' + ', '.join(sorted(expected - counts.keys())))
rows = []
failed = []
for name, (total, hit) in sorted(counts.items()):
    pct = 100 * hit / total
    print(f'{name}: {hit}/{total} ({pct:.2f}%)')
    rows.append(f'<tr><td>{html.escape(name)}</td><td>{hit}/{total}</td><td>{pct:.2f}%</td></tr>')
    if pct <= a.minimum:
        failed.append(name)
Path(a.html).write_text('<meta charset="utf-8"><h1>Go coverage by file</h1><table border=1><tr><th>File</th><th>Statements</th><th>Coverage</th></tr>' + ''.join(rows) + '</table>')
if failed:
    raise SystemExit('Below or equal to threshold: ' + ', '.join(failed))
