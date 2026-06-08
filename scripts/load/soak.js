import { sleep } from 'k6';
import http from 'k6/http';
import { BASE_URL, issueToken, authHeaders, ensureSeedData } from './common.js';

const productID = __ENV.SOAK_PRODUCT_ID || 'load-p1';

export const options = {
  scenarios: {
    soak: {
      executor: 'constant-vus',
      vus: Number(__ENV.SOAK_VUS || 120),
      duration: __ENV.SOAK_DURATION || '30m',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.02'],
    http_req_duration: ['p(95)<350', 'p(99)<600'],
  },
};

export function setup() {
  ensureSeedData(productID);
}

export default function () {
  const uid = `soak-u-${__VU}`;
  const token = issueToken(uid);
  if (!token) {
    sleep(0.5);
    return;
  }

  const res = http.post(
    `${BASE_URL}/orders`,
    JSON.stringify({ userID: uid, idempotencyKey: `order-${uid}-${__ITER}`, items: [{ productID, quantity: 1 }] }),
    { headers: authHeaders(token), tags: { name: 'create_order' } },
  );

  if (res.status === 200) {
    const orderID = res.json('order_id');
    if (orderID) {
      http.post(`${BASE_URL}/payments/${orderID}/pay`, null, {
        headers: { ...authHeaders(token), 'Idempotency-Key': `pay-${orderID}` },
        tags: { name: 'pay_order' },
      });
    }
  }

  sleep(0.3);
}
