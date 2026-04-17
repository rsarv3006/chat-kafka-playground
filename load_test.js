import http from "k6/http";
import { check, sleep } from "k6";

// --- Configuration Variables ---
const TARGET_URL = "http://localhost:9999/text";
const VIRTUAL_USERS = 1000; // Matches your request: 100 VUs
const TEST_DURATION = "30s"; // Recommended: Run for a stable period like 30 seconds

// --- Custom Headers and Body ---
const HEADERS = {
  Accept: "application/json, application/xml",
  "Content-Type": "_/_",
};

const BODY = JSON.stringify({ name: "string" });

// --- Test Execution ---
export const options = {
  vus: VIRTUAL_USERS,
  duration: TEST_DURATION,
  // Reporting options (you can change these)
  thresholds: {
    http_req_failed: ["rate<0.01"], // Less than 1% failure rate
    http_req_duration: ["p(95)<300"], // 95% of requests must finish under 300ms
  },
};

export default function () {
  // This is the core request loop that all 100 VUs will execute.

  const res = http.post(TARGET_URL, BODY, {
    headers: HEADERS,
    // Timeout is generally better set in the options, but we leave it out
    // to let k6 use its default robust timeout.
  });

  // 1. Assertions (Checks)
  // This block automatically verifies the response status code,
  // body size, or content.
  check(res, {
    "is status 200": (r) => r.status === 200,
    "has content": (r) => r.body.length > 0,
  });

  // 2. Throttling/Ramp Down
  // This small sleep prevents the virtual users from hammering the service
  // instantly, giving the service a small breather.
  sleep(0.1);
}
