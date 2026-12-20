from pathlib import Path
import html
import argparse
p=argparse.ArgumentParser(); p.add_argument("--output",default="coverage.html"); p.add_argument("--minimum",type=float,default=85); p.add_argument("--only", nargs="+"); args=p.parse_args()
files=['Array.cpp','ForwardList.cpp','List.cpp','Queue.cpp','Stack.cpp','FullBinaryTree.cpp','Hash.h','HashSet.h','OpenTable.h','Serialization.cpp','ObjectIO.h','FileIO.h']
if args.only: files=args.only
parts=[]; total=hit=0
failed=[]; table=[]
for name in files:
    rows=[]; n=k=0
    path=Path(name+'.gcov')
    if not path.exists(): raise SystemExit(f"Missing coverage file: {path}")
    for line in path.read_text().splitlines():
        fields=line.split(':',2)
        if len(fields)!=3: continue
        count=fields[0].strip(); color='white'
        if count in ('#####','====='): n+=1; color='#ffd9d9'
        elif count.rstrip('*').isdigit(): n+=1; k+=1; color='#d8f5d0'
        rows.append(f'<span style="background:{color}">{html.escape(line)}</span>')
    if not n: raise SystemExit(f"No executable lines: {name}")
    pct=100*k/n
    print(f"{name}: {k}/{n} ({pct:.2f}%)")
    table.append(f"<tr><td>{name}</td><td>{k}/{n}</td><td>{pct:.2f}%</td></tr>")
    if pct <= args.minimum: failed.append(name)
    total+=n;hit+=k;parts.append(f'<h2>{name}: {k}/{n}</h2><pre>'+ '\n'.join(rows)+'</pre>')
summary=f'{hit}/{total} ({100*hit/total:.1f}%)'
Path(args.output).write_text('<meta charset="utf-8"><title>C++ coverage</title><h1>Coverage: '+summary+'</h1><table border=1><tr><th>File</th><th>Lines</th><th>Coverage</th></tr>'+''.join(table)+'</table>'+''.join(parts))
print(summary)
if failed: raise SystemExit("Below or equal to threshold: " + ", ".join(failed))
