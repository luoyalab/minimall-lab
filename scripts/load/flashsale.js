import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, issueToken, authHeaders } from './common.js';

const activityID = __ENV.FLASH_ACTIVITY_ID || 'fsa-load';
const productID = __ENV.FLASH_PRODUCT_ID || 'load-p1';

export const options = {
  scenarios: {
    flash_sale_burst: {
      executor: 'ramping-arrival-rate',
      startRate: 200,
      timeUnit: '1s',
      preAllocatedVUs: 100,
      maxVUs: 1500,
      stages: [
        { target: 500, duration: '20s' },
        { target: 2000, duration: '20s' },
        { target: 3000, duration: '15s' },
        { target: 500, duration: '20s' },
      ],
    },
  },
  thresholds: {
    'http_req_failed{name:flash_reserve}': ['rate<0.02'],
    'http_req_duration{name:flash_reserve}': ['p(95)<180', 'p(99)<300'],
  },
};

export default function () {
  const uid = `flash-u-${__VU}-${__ITER}`;
  const token = issueToken(uid);
  if (!token) {
    return;
  }
  const body = {
    productId: productID,
    quantity: 1,
    idempotencyKey: `idem-${uid}-${__ITER}`,
  };
  const res = http.post(`${BASE_URL}/flash-sales/${activityID}/reserve`, JSON.stringify(body), {
    headers: authHeaders(token),
    tags: { name: 'flash_reserve' },
  });
  check(res, {
    'flash reserve status valid': (r) => [200, 409, 400].includes(r.status),
  });
  sleep(0.05);
}
