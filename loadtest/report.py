"""Print one TSV row per k6 plateau. Preserve failed and partial runs."""
import csv
import json
import sys


def row(name, d):
    c = d['counters']
    latency = d['client_ms']
    # Early baselines counted failed writes as reads. Always use the
    # redirect histogram count to compare positive hit shares.
    hits = c.get('hit', 0) + c.get('local_hit', 0)
    seconds = d['seconds']
    return [name, d['mix'], d['replicas'], d['phase'], seconds, d['target'],
            d.get('actual_rps', 'NA'), d['completed_per_s'], d['http'], d['invalid'],
            d['dropped'], *[latency['p(%s)' % p] for p in (50, 95, 99)],
            *d['server_ms'], hits / c['+Inf'] if c.get('+Inf') else 'NA',
            c.get('select', 0)/seconds, c.get('insert', 0)/seconds,
            *d['peak_app_pct_kib_client_pct_kib']]


if __name__ == '__main__':
    writer = csv.writer(sys.stdout, delimiter='\t', lineterminator='\n')
    writer.writerow(('file mix replicas phase seconds target actual_rps completed_per_s '
                     'http invalid dropped client50_ms client95_ms client99_ms server50_ms '
                     'server95_ms server99_ms hit_fraction select_s insert_s '
                     'app_pct app_kib k6_pct k6_kib').split())
    for path in sys.argv[1:]:
        with open(path) as source:
            for line in source:
                values = row(path, json.loads(line))
                writer.writerow([round(v, 4) if isinstance(v, float) else v for v in values])
