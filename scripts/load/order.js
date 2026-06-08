import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, issueToken, authHeaders, ensureSeedData } from './common.js';

const productID = __ENV.ORDER_PRODUCT_ID || 'load-p1';

export const options = {
  scenarios: {
    order_flow: {
      executor: 'constant-arrival-rate',
      rate: Number(__ENV.ORDER_RATE || 150),
      timeUnit: '1s',
      duration: __ENV.ORDER_DURATION || '2m',
      preAllocatedVUs: 100,
      maxVUs: 800,
    },
  },
  thresholds: {
    'http_req_failed{name:create_order}': ['rate<0.02'],
    'http_req_duration{name:create_order}': ['p(95)<250', 'p(99)<400'],
  },
};

export function setup() {
  ensureSeedData(productID);
}

export default function () {
  const uid = `order-u-${__VU}-${__ITER}`;
  const token = issueToken(uid);
  if (!token) return;

  http.post(`${BASE_URL}/users`, JSON.stringify({ userID: uid, nickname: uid }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'seed_user_each' },
  });

  const createRes = http.post(
    `${BASE_URL}/orders`,
    JSON.stringify({ userID: uid, idempotencyKey: `order-${uid}`, items: [{ productID, quantity: 1 }] }),
    { headers: authHeaders(token), tags: { name: 'create_order' } },
  );

  check(createRes, {
    'create order status valid': (r) => [200, 409].includes(r.status),
  });

  if (createRes.status === 200) {
    const orderID = createRes.json('order_id');
    if (orderID) {
      const payRes = http.post(`${BASE_URL}/payments/${orderID}/pay`, null, {
        headers: { ...authHeaders(token), 'Idempotency-Key': `pay-${orderID}` },
        tags: { name: 'pay_order' },
      });
      check(payRes, { 'pay status valid': (r) => [200, 400, 409].includes(r.status) });
    }
  }

  sleep(0.1);
}
