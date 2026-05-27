import { check, sleep } from 'k6';
import http from 'k6/http';
import { BASE_URL } from './common.js';

export const options = {
  scenarios: {
    login_spike: {
      executor: 'ramping-arrival-rate',
      startRate: 100,
      timeUnit: '1s',
      preAllocatedVUs: 50,
      maxVUs: 500,
      stages: [
        { target: 300, duration: '30s' },
        { target: 800, duration: '30s' },
        { target: 200, duration: '20s' },
      ],
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<80', 'p(99)<150'],
  },
};

export default function () {
  const uid = `login-${__VU}-${__ITER}`;
  const res = http.post(`${BASE_URL}/auth/token`, JSON.stringify({ userID: uid }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'auth_token' },
  });
  check(res, {
    'login status 200': (r) => r.status === 200,
    'token returned': (r) => !!r.json('token'),
  });
  sleep(0.1);
}
