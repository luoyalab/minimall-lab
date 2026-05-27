import http from 'k6/http';
import { check } from 'k6';

export const BASE_URL = __ENV.BASE_URL || 'http://localhost:18000';

export function issueToken(userID) {
  const res = http.post(`${BASE_URL}/auth/token`, JSON.stringify({ userID }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'auth_token' },
  });
  check(res, { 'token status 200': (r) => r.status === 200 });
  return res.json('token') || '';
}

export function authHeaders(token) {
  return { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` };
}

export function ensureSeedData(productID = 'load-p1') {
  http.post(`${BASE_URL}/users`, JSON.stringify({ userID: 'load-u1', nickname: 'LoadUser' }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'seed_user' },
  });
  http.post(`${BASE_URL}/products`, JSON.stringify({ productID, name: 'Load Product', price: 100 }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'seed_product' },
  });
  http.post(`${BASE_URL}/inventory`, JSON.stringify({ productID, quantity: 100000 }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'seed_inventory' },
  });
}
