"""Run one bounded staircase against disposable loopback services."""
import argparse
import collections
import contextlib
import http.client
import json
import os
import re
import socket
import subprocess as sp
import sys
import tempfile
import time
import urllib.request


def output(*args):
    return sp.check_output(args, text=True).strip()


def container(stack, port, *args):
    # Docker may reassign an ephemeral published port after a restart.
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        published = sock.getsockname()[1]
    cid = output('docker', 'run', '-d', '--memory=512m', '-p', f'127.0.0.1:{published}:{port}', *args)
    stack.callback(output, 'docker', 'rm', '-fv', cid)
    return cid, output('docker', 'port', cid, str(port)).split(':')[-1]


def wait(url):
    start = time.monotonic()
    while time.monotonic() - start < 10:
        try:
            with urllib.request.urlopen(url, timeout=1):
                return round(time.monotonic() - start, 3)
        except OSError:
            time.sleep(.05)
    raise RuntimeError('service unavailable')


def scrape(hosts):
    totals = collections.Counter()
    for host in hosts:
        with urllib.request.urlopen(host + '/metrics', timeout=3) as response:
            for line in response.read().decode().splitlines():
                if line.startswith('http_request_duration_seconds_bucket{') and 'GET /{code}' in line:
                    key = re.search('le="([^"]+)"', line)[1]
                elif line.startswith(('cache_requests_total{', 'db_query_duration_seconds_count{')):
                    key = re.search('="([^"]+)"', line)[1]
                else:
                    continue
                totals[key] += int(float(line.split()[-1]))
    return totals


def percentile(delta, q):
    total = delta['+Inf']
    prev = lower = 0
    for bound in sorted((float(k), k) for k in delta if k[0].isdigit()):
        upper, key = bound
        n = delta[key]
        if n >= total*q and n > prev:
            return round(1000*(lower+(upper-lower)*(total*q-prev)/(n-prev)), 4)
        prev, lower = n, upper


def hold(args, hosts, apps, codes, redis, rate, seconds, phase):
    # Do not compete with other work when the host is already saturated.
    if os.getloadavg()[0] > (os.cpu_count() or 1):
        raise RuntimeError('one-minute load exceeds logical CPU count')
    before = scrape(hosts)
    env = dict(os.environ, HOSTS=','.join(hosts), RATE=str(rate), MIX=args.mix,
               SECONDS_HOLD=str(seconds), CODES=codes, GOMAXPROCS=str(args.client_cpus), K6_NO_USAGE_REPORT='true')
    start = time.monotonic()
    client = sp.Popen(['k6', 'run', '-q', 'loadtest/hold.js'], env=env, stdout=sp.PIPE, text=True)
    samples = []
    events = {}
    with client:
        while client.poll() is None:
            elapsed = time.monotonic() - start
            if phase == 'cycle':
                if elapsed >= seconds/3 and not events:
                    output('docker', 'stop', '-t', '1', redis)
                    events['stop_done_s'] = round(time.monotonic()-start, 3)
                if elapsed >= seconds*2/3 and 'start_s' not in events:
                    events['start_s'] = round(elapsed, 3)
                    output('docker', 'start', redis)
                    wait(hosts[0] + '/health')
                    events['healthy_s'] = round(time.monotonic()-start, 3)
            rows = output('ps', '-o', 'pid=,%cpu=,rss=', '-p',
                          ','.join(str(p.pid) for p in apps+[client])).splitlines()
            cpu = rss = gen = mem = 0
            for row in rows:
                pid, pct, kb = row.split()
                if int(pid) == client.pid:
                    gen, mem = float(pct), int(kb)
                else:
                    cpu += float(pct)
                    rss += int(kb)
            samples.append((cpu, rss, gen, mem))
            if (rss+mem > 2000000 or elapsed > seconds+15 or
                    os.getloadavg()[0] > 1.25*(os.cpu_count() or 1)):
                client.kill()
                raise RuntimeError('resource or time limit')
            time.sleep(.45)
        if client.returncode:
            raise RuntimeError('k6 failed')
        data = json.load(client.stdout)
    delta = scrape(hosts) - before
    reads = delta['+Inf']
    data.update(load_1m=os.getloadavg()[0], client_cpus=args.client_cpus, phase=phase, mix=args.mix, replicas=args.n, target=rate, seconds=seconds,
                completed_per_s=data['completed']/seconds, events=events,
                server_ms=[percentile(delta, q) for q in (.5, .95, .99)],
                hit_fraction=(delta['hit']+delta['local_hit'])/reads if reads else None, counters=dict(delta),
                peak_app_pct_kib_client_pct_kib=[max(col) for col in zip(*samples)])
    print(json.dumps(data), flush=True)
    return (data['completed'] >= .99*rate*seconds and data['invalid'] < .001*data['http']
            and data['client_ms']['p(99)'] < 50 and data['dropped'] < .01*rate*seconds)


def verify_links(hosts):
    # Use HTTPConnection so a redirect can never take the probe off loopback.
    for i, writer in enumerate(hosts):
        dest = f'https://example.com/replica/{i}'
        with contextlib.closing(http.client.HTTPConnection(writer[7:], timeout=3)) as conn:
            conn.request('POST', '/shorten', json.dumps({'url': dest}))
            res = conn.getresponse()
            if res.status != 201:
                raise RuntimeError('create failed')
            code = json.load(res)['code']
        for reader in hosts[i+1:] + hosts[:i+1]:
            with contextlib.closing(http.client.HTTPConnection(reader[7:], timeout=3)) as conn:
                conn.request('GET', '/' + code)
                res = conn.getresponse()
                if res.status != 302 or res.getheader('Location') != dest:
                    raise RuntimeError('replica returned the wrong link')
    print(f'checked {len(hosts)**2} immediate redirects', file=sys.stderr)


def run(args, stack):
    tmp = stack.enter_context(tempfile.TemporaryDirectory())
    codes = tmp + '/codes'
    pg, dbport = container(stack, 5432, '-e', 'POSTGRES_PASSWORD=local', 'postgres:17-alpine')
    redis, port = container(stack, 6379, 'redis:7.4-alpine', 'redis-server', '--save', '',
                            '--maxmemory', '256mb', '--maxmemory-policy', 'allkeys-lru')
    env = dict(os.environ, DATABASE_URL=f'postgres://postgres:local@127.0.0.1:{dbport}/postgres?sslmode=disable',
               REDIS_URL=f'redis://127.0.0.1:{port}', SHORTCODE_KEY='synthetic-audit-only',
               RATE_LIMIT_ALLOWLIST='127.0.0.1', GOMAXPROCS='2', BASE_URL='http://localhost')
    for _ in range(40):
        if not sp.call(['docker', 'exec', pg, 'pg_isready', '-h', '127.0.0.1', '-U', 'postgres'], stdout=sp.DEVNULL):
            break
        time.sleep(.25)
    apps, hosts = [], []
    for i in range(args.n):
        with socket.socket() as s:
            s.bind(('127.0.0.1', 0))
            env['ADDR'] = '127.0.0.1:' + str(s.getsockname()[1])
        app = sp.Popen([args.server], env=env, stderr=sp.DEVNULL)
        stack.callback(app.wait)
        stack.callback(app.terminate)
        apps.append(app)
        hosts.append('http://' + env['ADDR'])
        wait(hosts[-1] + '/health')
        if i == 0:
            sp.run([args.seed, '-out', codes], env=env, check=True)
    time.sleep(1.2)

    if args.verify:
        verify_links(hosts)
        output('docker', 'stop', '-t', '1', redis)
        verify_links(hosts)
        return

    def step(rate, seconds, phase):
        return hold(args, hosts, apps, codes, redis, rate, seconds, phase)

    if not step(1000, 3, 'cold'):
        return
    for rate in args.rates:
        if not step(rate, args.seconds, 'warm'):
            return
    if args.failure:
        step(5000, 18, 'cycle')
        output('docker', 'stop', '-t', '1', redis)
        step(5000, args.seconds, 'stopped')
        output('docker', 'start', redis)
        wait(hosts[0] + '/health')
        step(5000, args.seconds, 'restart')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('server')
    parser.add_argument('seed')
    parser.add_argument('-n', type=int, choices=[1, 2, 4], default=1)
    parser.add_argument('--mix', choices=['mixed', 'redirect'], default='redirect')
    parser.add_argument('--seconds', type=int, default=15)
    parser.add_argument('--rates', type=int, nargs='+', default=[5000, 10000, 15000, 20000, 25000, 30000])
    parser.add_argument('--verify', action='store_true')
    parser.add_argument('--client-cpus', type=int, choices=[2, 4], default=4)
    parser.add_argument('--failure', action='store_true')
    opts = parser.parse_args()
    if opts.failure and opts.rates[-1] != 5000:
        parser.error('end at 5000 before cycling Redis')
    if opts.rates != sorted(opts.rates) or opts.rates[0] > 5000 or any(
            b-a > 5000 for a, b in zip(opts.rates, opts.rates[1:])):
        parser.error('start at or below 5000 and increase by at most 5000')
    if not (3 <= opts.seconds <= 300 and 0 < min(opts.rates) and max(opts.rates) <= 50000):
        parser.error('use 3–300 seconds and 1–50000 requests/s')
    with contextlib.ExitStack() as cleanup:
        run(opts, cleanup)
