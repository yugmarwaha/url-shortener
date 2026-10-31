// Abuse test (ADR 0011). k6 acts as one attacker IP that is not allowlisted.
// It sends far more than the per-IP limits (ADR 0015) and checks that the
// excess gets 429 while Postgres load stays flat.
//
// Run from the repo root with the allowlist empty (see loadtest/README.md):
//   k6 run loadtest/abuse.js

import http from 'k6/http';
import { check } from 'k6';
import { Rate } from 'k6/metrics';
import { SharedArray } from 'k6/data';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const DURATION = __ENV.DURATION || '60s';

const codes = new SharedArray('codes', () =>
  open(__ENV.CODES || './data/codes.txt').split('\n').filter(Boolean).slice(0, 1000),
);

const redirectLimited = new Rate('redirect_limited');
const createLimited = new Rate('create_limited');

export const options = {
  scenarios: {
    redirect_flood: {
      executor: 'constant-arrival-rate',
      exec: 'redirect',
      rate: 2000,
      timeUnit: '1s',
      duration: DURATION,
      preAllocatedVUs: 100,
      maxVUs: 1000,
    },
    create_flood: {
      executor: 'constant-arrival-rate',
      exec: 'create',
      rate: 50,
      timeUnit: '1s',
      duration: DURATION,
      preAllocatedVUs: 10,
      maxVUs: 200,
    },
  },
  thresholds: {
    // Limits: redirects 100/s, creates 10/min. Most of the flood must bounce.
    redirect_limited: ['rate>0.9'],
    create_limited: ['rate>0.99'],
    // Every response is a 302, 201, or 429. No 5xx.
    checks: ['rate==1'],
  },
  maxRedirects: 0,
  discardResponseBodies: true,
  summaryTrendStats: ['avg', 'p(50)', 'p(95)', 'p(99)', 'max', 'count'],
};

http.setResponseCallback(http.expectedStatuses(201, 302, 429));

export function redirect() {
  const res = http.get(`${BASE_URL}/${codes[Math.floor(Math.random() * codes.length)]}`, {
    tags: { name: 'GET /{code}' },
  });
  redirectLimited.add(res.status === 429);
  check(res, { 'redirect is 302 or 429': (r) => r.status === 302 || r.status === 429 });
}

export function create() {
  const res = http.post(`${BASE_URL}/shorten`, JSON.stringify({ url: `https://example.com/abuse/${Date.now()}` }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'POST /shorten' },
  });
  createLimited.add(res.status === 429);
  check(res, { 'create is 201 or 429': (r) => r.status === 201 || r.status === 429 });
}
