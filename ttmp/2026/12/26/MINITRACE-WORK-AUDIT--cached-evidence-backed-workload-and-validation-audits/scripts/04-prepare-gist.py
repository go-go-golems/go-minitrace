#!/usr/bin/env python3
"""Prepare only approved human-readable reports and generic commands."""
import json
import re
import sys
from pathlib import Path
T = Path(__file__).resolve().parents[1]
repo = next(p for p in T.parents if (p/'go.mod').exists())
out = T/'sources/gist'
report = Path(sys.argv[1]).read_text()
report = report.replace('Manuel', 'the operator')
(out/'FINDINGS.md').write_text(report)
(out/'GUIDE.md').write_text((T/'design-doc/01-workload-audits-without-repeated-imports-or-invented-precision.md').read_text())
for name in ('workload.js', 'claim-candidates.js'):
    (out/name).write_text((repo/'pkg/minitracecmd/core/workaudit'/name).read_text())
files = {}
for name in ('README.md', 'DIARY.md', 'GUIDE.md', 'FINDINGS.md',
             'workload.js', 'claim-candidates.js'):
    content = (out/name).read_text()
    assert not re.search(r'/home/|\b\w+\.local\b|\b(?:\d{1,3}\.){3}\d{1,3}\b|-----BEGIN .*PRIVATE KEY', content), name
    files[name] = {'content': content}
(T/'sources/gist-payload.json').write_text(json.dumps({'files': files}))
print('Prepared six allowlisted files; common local paths/addresses absent')
