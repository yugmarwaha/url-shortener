// One independent plateau. The runner owns warmup and the arrival staircase.
import http from 'k6/http';
import exec from 'k6/execution';
import { SharedArray } from 'k6/data';
import { Counter, Trend } from 'k6/metrics';

const codes = new SharedArray('codes', () => open(__ENV.CODES).trim().split('\n'));
const hosts = __ENV.HOSTS.split(',');
const failed = new Counter('invalid');
const redirects = new Trend('redirect_ms', true);
export const options = {
  scenarios: { hold: {
    executor: 'constant-arrival-rate', rate: Number(__ENV.RATE),
    duration: __ENV.SECONDS_HOLD + 's', preAllocatedVUs: 160, maxVUs: 160,
  }},
  systemTags: ['name', 'status', 'method', 'scenario'],
  maxRedirects: 0, discardResponseBodies: true,
  summaryTrendStats: ['p(50)', 'p(95)', 'p(99)', 'max', 'count'],
};

export default function () {
  const i = exec.scenario.iterationInTest;
  const host = hosts[(i + Math.floor(i / 100)) % hosts.length];
  const params = {timeout: '2s', tags: {name: 'redirect'}};
  if (__ENV.MIX === 'mixed' && i % 100 === 99) {
    const r = http.post(host + '/shorten', JSON.stringify({url: 'https://example.com/load/' + i}),
      {timeout: '2s', tags: {name: 'create'}, headers: {'Content-Type': 'application/json'}});
    failed.add(Number(r.status !== 201));
    return;
  }
  // Deterministic ranks across repetitions, independent of VU scheduling.
  const u = (Math.imul(i, 2654435761) >>> 0) / 4294967296;
  const j = Math.floor(Math.pow(codes.length, u)) - 1;
  const r = http.get(host + '/' + codes[j], params);
  redirects.add(r.timings.duration);
  failed.add(Number(r.status !== 302 || r.headers.Location !== 'https://example.com/seed/' + (j + 1)));
}

export function handleSummary({metrics: m}) {
  const count = name => m[name]?.values.count || 0;
  return {stdout: JSON.stringify({
    actual_rps: m.http_reqs.values.rate, http: count('http_reqs'), completed: count('iterations'), invalid: count('invalid'),
    dropped: count('dropped_iterations'), client_ms: m.redirect_ms.values,
  })};
}
