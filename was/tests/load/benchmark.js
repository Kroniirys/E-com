import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Rate } from 'k6/metrics';

const fixture = JSON.parse(open(__ENV.FIXTURE || '/fixtures.json'));
const base = __ENV.BASE_URL || 'http://127.0.0.1:18095';
const origin = __ENV.ORIGIN || 'http://127.0.0.1:18096';
const mode = __ENV.MODE || 'catalog';
const unexpected = new Rate('unexpected_responses');
const completed = new Counter('completed_checkouts');
const expectedConflict = new Counter('expected_business_conflicts');
export const options = {
  vus: Number(__ENV.VUS || 50), duration: __ENV.DURATION || '20s',
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(95)', 'p(99)'],
  // No latency threshold is invented; functional outcomes are reported separately.
};
function request(method, path, body, token, key) {
  const headers = { Origin: origin, 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  if (key) headers['Idempotency-Key'] = key;
  const r = http.request(method, `${base}${path}`, body ? JSON.stringify(body) : null,
    { headers, tags: { name: path.replace(/[0-9a-f-]{36}/g, ':id') }, timeout: '10s' });
  const ok = [200, 201, 204].includes(r.status);
  unexpected.add(!ok);
  check(r, { 'expected HTTP outcome': () => ok });
  if (r.status === 409) expectedConflict.add(1);
  return r;
}
function data(r) { try { return r.json('data'); } catch (_) { return null; } }
export default function () {
  const buyer = fixture.buyers[(__VU - 1) % fixture.buyers.length];
  const product = fixture.products[(__VU - 1) % fixture.products.length];
  if (mode === 'login') {
    request('POST', '/api/v1/auth/login', { email: buyer.email, password: fixture.password });
    sleep(15);
  } else if (mode === 'checkout' || (mode === 'mixed' && __ITER % 4 === 0)) {
    const cart = data(request('POST', '/api/v1/cart/items', { product_id: product, quantity: 1 }, buyer.token));
    if (!cart) return;
    const key = `load_${__ENV.RUN_ID}_${__VU}_${__ITER}`;
    const order = request('POST', '/api/v1/orders', { address_id: buyer.address, cart_version: cart.version, quote_hash: cart.quote_hash, payment_method: 'COD' }, buyer.token, key);
    if (order.status === 201) completed.add(1);
    sleep(0.2);
  } else {
    request('GET', '/api/v1/products?page_size=10&q=Load&sort=price_asc');
    request('GET', `/api/v1/products/${product}`);
    sleep(0.2);
  }
}
