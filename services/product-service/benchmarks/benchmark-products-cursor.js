import http from "k6/http";
import { check, sleep } from "k6";

const BASE_URL = __ENV.BASE_URL || "http://localhost:8081";
const LIMIT = Number(__ENV.LIMIT || 10);
const MAX_VUS = Number(__ENV.MAX_VUS || 20);
const EXPECTED_TOTAL = 100000;

export const options = {
  stages: [
    { duration: "30s", target: Math.ceil(MAX_VUS / 2) },
    { duration: "30s", target: MAX_VUS },
    { duration: "60s", target: MAX_VUS },
    { duration: "30s", target: 0 },
  ],
  summaryTrendStats: ["avg", "min", "med", "max", "p(90)", "p(95)", "p(99)"],
  thresholds: {
    http_req_failed: ["rate<0.01"],
    checks: ["rate>0.99"],
  },
};

export default function () {
  const totalPages = Math.ceil(EXPECTED_TOTAL / LIMIT);
  const page = Math.floor(Math.random() * totalPages) + 1;
  const afterID = (page - 1) * LIMIT;

  const url =
    `${BASE_URL}/api/v1/products/cursor?after_id=${afterID}&limit=${LIMIT}`;

  const response = http.get(url, {
    tags: {
      endpoint: "get_products_cursor",
      limit: String(LIMIT),
    },
  });

  let body;
  try {
    body = response.json();
  } catch {
    body = null;
  }

  const expectedFirstID = afterID + 1;
  const expectedLastID = afterID + LIMIT;
  const expectedHasMore = expectedLastID < EXPECTED_TOTAL;

  check(response, {
    "status is 200": (r) => r.status === 200,
    "response has data": () =>
      body !== null && Array.isArray(body.data),
    "limit is correct": () =>
      body !== null && body.limit === LIMIT,
    "data count is correct": () =>
      body !== null && body.data.length === LIMIT,
    "first ID is correct": () =>
      body !== null &&
      body.data.length > 0 &&
      body.data[0].id === expectedFirstID,
    "last ID is correct": () =>
      body !== null &&
      body.data.length > 0 &&
      body.data[body.data.length - 1].id === expectedLastID,
    "next cursor is correct": () =>
      body !== null && body.next_cursor === expectedLastID,
    "has_more is correct": () =>
      body !== null && body.has_more === expectedHasMore,
  });

  sleep(1);
}
