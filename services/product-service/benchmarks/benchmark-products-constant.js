
import http from "k6/http";
import { check } from "k6";

const BASE_URL = __ENV.BASE_URL || "http://localhost:8081";
const LIMIT = Number(__ENV.LIMIT || 10);
const RATE = Number(__ENV.RATE || 500);
const DURATION = __ENV.DURATION || "2m";
const PRE_ALLOCATED_VUS = Number(__ENV.PRE_ALLOCATED_VUS || 100);
const MAX_VUS = Number(__ENV.MAX_VUS || 1000);
const TOTAL_RECORDS = 100000;

export const options = {
  scenarios: {
    cursor_constant_rate: {
      executor: "constant-arrival-rate",
      rate: RATE,
      timeUnit: "1s",
      duration: DURATION,
      preAllocatedVUs: PRE_ALLOCATED_VUS,
      maxVUs: MAX_VUS,
    },
  },

  thresholds: {
    http_req_failed: ["rate<0.01"],
    checks: ["rate>0.99"],
    dropped_iterations: ["count==0"],
    http_req_duration: ["p(95)<50", "p(99)<100"],
  },
};

export default function () {
  const totalPages = Math.ceil(TOTAL_RECORDS / LIMIT);

  const page = Math.floor(Math.random() * totalPages) + 1;
  const afterID = (page - 1) * LIMIT;

  const expectedCount = Math.min(
    LIMIT,
    TOTAL_RECORDS - afterID
  );

  const url =
    `${BASE_URL}/api/v1/products/cursor` +
    `?after_id=${afterID}&limit=${LIMIT}`;

  const response = http.get(url);

  let body;

  try {
    body = response.json();
  } catch (_) {
    body = null;
  }

  const data = body?.data || [];

  check(response, {
    "status is 200": (r) => r.status === 200,

    "response has data": () =>
      body !== null && Array.isArray(body.data),

    "limit is correct": () =>
      body !== null && body.limit === LIMIT,

    "data count is correct": () =>
      data.length === expectedCount,

    "first ID is correct": () =>
      data.length > 0 &&
      data[0].id === afterID + 1,

    "last ID is correct": () =>
      data.length > 0 &&
      data[data.length - 1].id === afterID + expectedCount,

    "next cursor is correct": () =>
      body !== null &&
      body.next_cursor === afterID + expectedCount,

    "has_more is correct": () =>
      body !== null &&
      body.has_more === (afterID + expectedCount < TOTAL_RECORDS),
  });
}
