// Stepped load test (ADR 0023). Sends a fixed arrival rate, 99% redirects and
// 1% creates, stepping up until the service misses the SLO (ADR 0002).
//
// Run from the repo root after seeding (see loadtest/README.md):
//   k6 run loadtest/baseline.js

import http from 'k6/http';
import exec from 'k6/execution';
import { check } from 'k6';
import { SharedArray } from 'k6/data';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const STEPS = (__ENV.STEPS || '500,1000,2000,3000,4000,5000').split(',').map(Number);
const RAMP_S = Number(__ENV.RAMP_S || 10);
const HOLD_S = Number(__ENV.HOLD_S || 60);
const WRITE_SHARE = 0.01; // 100:1 read:write (ADR 0002)

const codes = new SharedArray('codes', () =>
  open(__ENV.CODES || './data/codes.txt').split('\n').filter(Boolean),
);

function stages(share) {
  return STEPS.flatMap((rate) => [
    { duration: `${RAMP_S}s`, target: Math.max(1, Math.round(rate * share)) },
    { duration: `${HOLD_S}s`, target: Math.max(1, Math.round(rate * share)) },
  ]);
}

// One threshold per step makes k6 print each step's numbers separately.
const thresholds = {};
for (const rate of STEPS) {
  thresholds[`http_req_duration{scenario:redirects,step:${rate}}`] = ['p(99)<50'];
  thresholds[`http_req_failed{step:${rate}}`] = ['rate<0.001'];
}

export const options = {
  scenarios: {
    redirects: {
      executor: 'ramping-arrival-rate',
      exec: 'redirect',
      startRate: 0,
      timeUnit: '1s',
      stages: stages(1 - WRITE_SHARE),
      preAllocatedVUs: 200,
      maxVUs: 3000,
    },
    creates: {
      executor: 'ramping-arrival-rate',
      exec: 'create',
      startRate: 0,
      timeUnit: '1s',
      stages: stages(WRITE_SHARE),
      preAllocatedVUs: 10,
      maxVUs: 300,
    },
  },
  thresholds,
  maxRedirects: 0, // measure the 302 itself, never fetch the long URL
  discardResponseBodies: true,
  summaryTrendStats: ['avg', 'p(50)', 'p(95)', 'p(99)', 'max', 'count'],
};

http.setResponseCallback(http.expectedStatuses(201, 302));

// stepTag names the step the test is in now, or "ramp" between steps.
function stepTag() {
  const elapsedS = (Date.now() - exec.scenario.startTime) / 1000;
  const block = RAMP_S + HOLD_S;
  const i = Math.min(Math.floor(elapsedS / block), STEPS.length - 1);
  return elapsedS - i * block < RAMP_S ? 'ramp' : String(STEPS[i]);
}

// zipfIndex picks index i with probability proportional to 1/(i+1): a few
// links get most clicks, like real traffic.
function zipfIndex(n) {
  return Math.min(n - 1, Math.floor(Math.pow(n, Math.random())) - 1);
}

export function redirect() {
  const code = codes[zipfIndex(codes.length)];
  const res = http.get(`${BASE_URL}/${code}`, { tags: { step: stepTag(), name: 'GET /{code}' } });
  check(res, { 'redirect is 302': (r) => r.status === 302 });
}

export function create() {
  const body = JSON.stringify({ url: `https://example.com/load/${exec.vu.idInTest}/${exec.scenario.iterationInTest}` });
  const res = http.post(`${BASE_URL}/shorten`, body, {
    headers: { 'Content-Type': 'application/json' },
    tags: { step: stepTag(), name: 'POST /shorten' },
  });
  check(res, { 'create is 201': (r) => r.status === 201 });
}
