import http from 'k6/http';
import { check, sleep, group } from 'k6';

// Konfigurasi via env: k6 run -e BASE_URL=http://localhost:8080 k6/load-test.js
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const API = `${BASE_URL}/api/v1`;

// Rate limiter diatur lewat .env aplikasi (RATE_LIMIT_PER_MINUTE, 0 = mati).
// Untuk load test besar pastikan nilainya 0 atau cukup tinggi agar tidak banjir 429.
export const options = {
  vus: Number(__ENV.VUS) || 1000,
  duration: __ENV.DURATION || '2m',
  thresholds: {
    http_req_failed: ['rate<0.05'],
    http_req_duration: ['p(95)<500'],
  },
};

const HEADERS = { 'Content-Type': 'application/json' };

// setup() jalan sekali: registrasi user khusus untuk test ini.
export function setup() {
  const email = `k6-${Date.now()}@loadtest.local`;
  const password = 'k6password';

  const res = http.post(
    `${API}/auth/register`,
    JSON.stringify({ full_name: 'K6 Load Tester', email: email, password: password }),
    { headers: HEADERS }
  );
  check(res, { 'register 201': (r) => r.status === 201 });

  return { email: email, password: password };
}

// Token di-cache per VU: login hanya di iterasi pertama VU tersebut.
// Login memicu bcrypt di server (berat di CPU) — kalau 1000 VU login tiap
// iterasi, yang teruji bcrypt-nya, bukan API-nya.
let token = '';

export default function (data) {
  group('health', () => {
    const res = http.get(`${API}/health`);
    check(res, { 'health 200': (r) => r.status === 200 });
  });

  if (!token) {
    group('auth: login', () => {
      const res = http.post(
        `${API}/auth/login`,
        JSON.stringify({ email: data.email, password: data.password }),
        { headers: HEADERS }
      );
      check(res, { 'login 200': (r) => r.status === 200 });
      token = res.json('data.access_token') || '';
    });
  }

  const authHeaders = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${token}`,
  };

  group('users: me', () => {
    const res = http.get(`${API}/users/me`, { headers: authHeaders });
    check(res, { 'me 200': (r) => r.status === 200 });
  });

  group('products: list', () => {
    const res = http.get(`${API}/products?limit=10&offset=0`);
    check(res, { 'list 200': (r) => r.status === 200 });
  });

  sleep(1);
}
