#!/usr/bin/env python3
"""Independent native reconciliation using first-record response membership."""
import json
from pathlib import Path
start, end = '2026-12-26T05:00:00', '2026-12-27T01:49:44'
ledger = {}
inside_records = set()
for source in Path('sources.txt').read_text().splitlines():
    with open(source) as f:
        for line in f:
            r = json.loads(line)
            if r.get('type') != 'assistant':
                continue
            m, ts = r.get('message', {}), r.get('timestamp', '')
            mid = m.get('id')
            if not mid or not ts:
                continue
            item = ledger.setdefault(mid, {'first': ts, 'usage': {}})
            item['first'] = min(item['first'], ts)
            if start <= ts < end:
                inside_records.add(mid)
            for k in ('input_tokens','output_tokens',
                      'cache_read_input_tokens','cache_creation_input_tokens'):
                item['usage'][k] = max(item['usage'].get(k,0),
                                      m.get('usage',{}).get(k,0))
selected = {k:v for k,v in ledger.items() if start <= v['first'] < end}
cold = json.loads(Path('results/native-v2/cold-workload.json').read_text())[0]
warm = json.loads(Path('results/native-v2/warm-workload.json').read_text())[0]
assert cold['totals'] == warm['totals']
assert not cold['cache']['hit'] and warm['cache']['hit']
assert warm['cache']['performance']['importMs'] == 0
assert warm['totals']['calls'] == len(selected)
assert warm['heuristicRows'] == 0
for key,native in [('input','input_tokens'),('output','output_tokens'),
                   ('cache_read','cache_read_input_tokens'),
                   ('cache_creation','cache_creation_input_tokens')]:
    expected = sum(v['usage'][native] for v in selected.values())
    assert warm['totals'][key] == expected, (key,expected)
    for dimension in ('effort','category','model'):
        assert abs(sum(v[key] for v in warm[dimension].values())-expected)<0.01
result = {'status':'PASS', 'response_count':len(selected),
          'totals':warm['totals'],
          'excluded_boundary_responses':{k:ledger[k]
              for k in sorted(inside_records-set(selected))},
          'cold_cache':cold['cache'], 'warm_cache':warm['cache']}
Path('results/native-v2/reconciliation.json').write_text(json.dumps(result,indent=2))
print(json.dumps(result,indent=2))
