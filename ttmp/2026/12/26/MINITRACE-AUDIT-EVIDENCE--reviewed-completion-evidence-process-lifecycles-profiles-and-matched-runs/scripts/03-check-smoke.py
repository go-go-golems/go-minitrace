#!/usr/bin/env python3
"""Validate the shipped-CLI synthetic fixture, not real model performance."""
import json
from pathlib import Path
p = Path(__file__).resolve().parents[1]/'reference/08-cli-smoke.json'
r = json.loads(p.read_text())[0]
assert r['processes'][0]['lifetime_ms'] == 10000
assert r['processes'][0]['known_wait_ms'] == 5000
assert r['comparisons'][0]['elapsed_ratio'] == 0.8
assert r['claims'][0]['links'][0]['status'] == 'missing'
assert r['claims'][0]['links'][1]['status'] == 'declared'
assert [x['category'] for x in r['classifications']] == [
    'monitoring', 'validation', 'unknown']
print('PASS: shipped CLI exercises all four sections on synthetic data')
