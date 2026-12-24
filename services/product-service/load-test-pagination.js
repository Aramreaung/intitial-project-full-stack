
import http from "k6/http";
import { check } from "k6";

const BASE_URL = (__ENV.BASE_URL || "http://localhost:8081").replace(/\/$/, "");
const PAGE_SIZE = 2;

export const options = {
  scenarios: {
    paginated_product_reads: {
      executor: "shared-iterations",
      vus: 1,
      iterations: 30,
      maxDuration: "30s",
    },
  },
  thresholds: {
    http_req_failed: ["rate==0"],
    checks: ["rate==1"],
  },
};

export default function () {
  const page = (__ITER % 2) + 1;

  const response = http.get(
    `${BASE_URL}/api/v1/products?page=${page}&limit=${PAGE_SIZE}`,
    {
      tags: {
        endpoint: "products",
        page: String(page),
      },
    },
  );

  let payload;
  try {
    payload = response.json();
  } catch {
    payload = null;
  }

  check(response, {
    "products endpoint returns HTTP 200": (res) => res.status === 200,
    "response contains valid pagination metadata": () =>
      payload !== null &&
      Array.isArray(payload.data) &&
      payload.page === page &&
      payload.limit === PAGE_SIZE &&
      Number.isInteger(payload.total) &&
      payload.total >= payload.data.length &&
      Number.isInteger(payload.total_pages) &&
      payload.total_pages === Math.ceil(payload.total / PAGE_SIZE) &&
      payload.data.length <= PAGE_SIZE,
  });
}
