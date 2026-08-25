/* global __ENV */
import http from "k6/http";
import { check } from "k6";

// One arm is one call-graph shape in front of the identical composed read.
// hops is the serial depth carried by each branch, width the fanout degree.
const SHAPES = {
  monolith: { host: "monolith", q: "" },
  serial1: { host: "gw-serial", q: "&hops=1" },
  serial3: { host: "gw-serial", q: "&hops=3" },
  serial5: { host: "gw-serial", q: "&hops=5" },
  fanout3: { host: "gw-fanout", q: "&width=3" },
  fanout5: { host: "gw-fanout", q: "&width=5" },
  bff: { host: "gw-bff", q: "&width=3&hops=2" },
};

const ARM = __ENV.ARM;
const TRANSPORT = __ENV.TRANSPORT || "none";
const SHAPE = SHAPES[ARM];
const LIMIT = __ENV.LIMIT || "4";
const T = TRANSPORT === "none" ? "" : `&t=${TRANSPORT}`;
const URL =
  __ENV.PATH_NAME === "floor"
    ? `http://${SHAPE.host}:8080/floor?user=1${SHAPE.q}${T}`
    : `http://${SHAPE.host}:8080/composed?user=1&limit=${LIMIT}${SHAPE.q}${T}`;

const RATE = Number(__ENV.RATE || 100);
const VUS = Number(__ENV.VUS || 64);
// maxVUs is capped per payload class rather than as a blind multiple of VUS.
// An open-loop executor allocates a VU per in-flight request, so an uncapped
// ceiling turns one transient stall into hundreds of concurrent multi-MB
// requests, which is enough to OOM a fanout gateway holding W merge buffers.
const MAXVUS = Number(__ENV.MAXVUS || VUS * 4);

export const options = {
  discardResponseBodies: false,
  summaryTrendStats: ["avg", "min", "med", "p(95)", "p(99)", "max"],
  scenarios: {
    // Open loop only: a fixed arrival rate, so a slower shape shows up as
    // latency rather than as a quietly reduced offered load.
    fixed: {
      executor: "constant-arrival-rate",
      rate: RATE,
      timeUnit: "1s",
      duration: __ENV.DURATION || "20s",
      preAllocatedVUs: VUS,
      maxVUs: MAXVUS,
    },
  },
};

export default function () {
  const res = http.get(URL);
  check(res, { "status 200": (r) => r.status === 200 });
}

export function handleSummary(data) {
  const m = data.metrics.http_req_duration.values;
  const drop = data.metrics.dropped_iterations;
  const line = {
    arm: ARM,
    transport: TRANSPORT,
    payload: __ENV.PAYLOAD || "floor",
    limit: Number(LIMIT),
    rate: RATE,
    vus: VUS,
    max_vus: MAXVUS,
    duration: __ENV.DURATION || "20s",
    rep: Number(__ENV.REP || 0),
    reqs: data.metrics.http_reqs.values.count,
    rps: data.metrics.http_reqs.values.rate,
    p50_ms: m.med,
    p95_ms: m["p(95)"],
    p99_ms: m["p(99)"],
    avg_ms: m.avg,
    max_ms: m.max,
    failed: data.metrics.http_req_failed.values.passes,
    dropped: drop ? drop.values.count : 0,
    recv_bytes: data.metrics.data_received.values.count,
    url: URL,
  };
  return { stdout: JSON.stringify(line, null, 2) + "\n" };
}
