import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, issueToken, authHeaders, ensureSeedData } from './common.js';

const productID = __ENV.MIXED_PRODUCT_ID || 'load-p1';

export const options = {
  scenarios: {
    mixed_business: {
      executor: 'ramping-vus',
      stages: [
        { duration: '30s', target: 100 },
        { duration: '1m', target: 300 },
        { duration: '1m', target: 500 },
        { duration: '30s', target: 0 },
      ],
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.03'],
    http_req_duration: ['p(95)<300', 'p(99)<500'],
  },
};

export function setup() {
  ensureSeedData(productID);
}

export default function () {
  const uid = `mix-u-${__VU}-${__ITER}`;
  const token = issueToken(uid);
  if (!token) return;

  http.post(`${BASE_URL}/users`, JSON.stringify({ userID: uid, nickname: uid }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'seed_user_each' },
  });

  const choose = __ITER % 10;
  if (choose < 2) {
    http.get(`${BASE_URL}/products/${productID}`, { tags: { name: 'get_product' } });
  } else if (choose < 7) {
    const res = http.post(
      `${BASE_URL}/orders`,
      JSON.stringify({ userID: uid, idempotencyKey: `order-${uid}`, items: [{ productID, quantity: 1 }] }),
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
  } else {
    http.get(`${BASE_URL}/admin/overview`, {
      headers: { 'X-Admin-Key': __ENV.ADMIN_KEY || 'minimall-admin-key' },
      tags: { name: 'admin_overview' },
    });
  }
  sleep(0.1);
}
