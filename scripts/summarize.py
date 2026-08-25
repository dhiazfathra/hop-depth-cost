#!/usr/bin/env python3
"""Fold results/raw/*.json into the headline tables. Rep 1 is warm-up, discarded.

Three things are reported separately on purpose, one variable per comparison:
shape (arm) at a fixed transport, transport at a fixed shape, and the
decomposition of each shape's floor into a serial sum or a slowest-of-N.
"""

import glob
import json
import os
import statistics as st

ARMS = ["monolith", "serial1", "serial3", "serial5", "fanout3", "fanout5", "bff"]
PAYLOADS = ["small", "medium", "large"]
TRANSPORTS = ["http", "grpc"]
SPREAD_FLAG = 0.20  # kept reps disagreeing by more than this on p99
BYTES_FLAG = 0.02  # response bytes diverging from monolith by more than this

rows = []
for f in sorted(glob.glob("results/raw/*_rep*.json")):
    d = json.load(open(f))
    if d["rep"] == 1:
        continue
    rows.append(d)

flags = []


def cell(arm, transport, payload):
    return [
        r
        for r in rows
        if r["arm"] == arm and r["transport"] == transport and r["payload"] == payload
    ]


def agg(c, key):
    v = [r[key] for r in c]
    return st.mean(v) if v else float("nan")


def spread(c, key):
    """Relative disagreement across kept reps: (max - min) / mean.

    Returns None when the cell has fewer than two kept reps, which is a
    missing measurement rather than a spread of zero. Callers render it as
    n/a; a bare nan in the table would read as a computed value.
    """
    v = [r[key] for r in c]
    if len(v) < 2 or st.mean(v) == 0:
        return None
    return (max(v) - min(v)) / st.mean(v)


def bytes_per_resp(c):
    v = [r["recv_bytes"] / r["reqs"] for r in c if r["reqs"]]
    return st.mean(v) if v else float("nan")


def floor_ms(arm, transport, key="p99_ms"):
    p = f"results/raw/floor_{arm}_{transport}.json"
    if not os.path.exists(p):
        return float("nan")
    return json.load(open(p))[key]


kept = len({r["rep"] for r in rows})
print("# Results\n")
print(
    f"Reps kept per cell: {kept} (rep 1 discarded as warm-up). "
    f"Executor: constant-arrival-rate, open loop.\n"
)
rates = {
    p: next((r["rate"] for r in rows if r["payload"] == p), None) for p in PAYLOADS
}


def cfg(payload, key):
    return next((r.get(key) for r in rows if r["payload"] == payload), None)


print(
    "Arrival rate: "
    + ", ".join(
        f"{p} {rates[p]}/s" if rates[p] else f"{p} not measured" for p in PAYLOADS
    )
    + ".\n"
)
print(
    "Per payload class: "
    + "; ".join(
        f"{p} {cfg(p, 'duration')} x {cfg(p, 'vus')}-{cfg(p, 'max_vus')} VUs"
        for p in PAYLOADS
        if rates[p]
    )
    + ".\n"
)

# --- shape, one transport at a time ----------------------------------------
for transport in TRANSPORTS:
    print(f"## Shape at fixed transport: {transport}\n")
    print(
        "| payload | arm | p50 ms | p95 ms | p99 ms | RPS | p99 spread | "
        "dp50 ms | dp50 % | dp99 ms | dp99 % |"
    )
    print("|---|---|---|---|---|---|---|---|---|---|---|")
    for payload in PAYLOADS:
        base = cell("monolith", "none", payload)
        b50, b99 = agg(base, "p50_ms"), agg(base, "p99_ms")
        for arm in ARMS:
            t = "none" if arm == "monolith" else transport
            c = cell(arm, t, payload)
            if not c:
                continue
            p50, p95, p99 = (agg(c, k) for k in ("p50_ms", "p95_ms", "p99_ms"))
            sp = spread(c, "p99_ms")
            mark = ""
            if sp is None:
                sp_txt = "n/a"
                flags.append(
                    f"incomplete cell: {arm}/{t}/{payload} has {len(c)} kept rep(s), "
                    f"too few to report a spread"
                )
            else:
                sp_txt = f"{sp * 100:.0f}%"
                if sp > SPREAD_FLAG:
                    mark = " !"
                    flags.append(
                        f"rep disagreement: {arm}/{t}/{payload} p99 spread "
                        f"{sp * 100:.0f}% across kept reps"
                    )
            dropped = sum(r.get("dropped", 0) for r in c)
            delivered = sum(r["reqs"] for r in c)
            if dropped > 0.01 * (dropped + delivered):
                flags.append(
                    f"offered rate not delivered: {arm}/{t}/{payload} dropped "
                    f"{dropped} of {dropped + delivered} iterations "
                    f"({dropped / (dropped + delivered) * 100:.1f}%)"
                )
            d = (
                ["--"] * 4
                if arm == "monolith"
                else [
                    f"{p50 - b50:+.2f}",
                    f"{(p50 / b50 - 1) * 100:+.0f}%",
                    f"{p99 - b99:+.2f}",
                    f"{(p99 / b99 - 1) * 100:+.0f}%",
                ]
            )
            print(
                f"| {payload} | {arm} | {p50:.2f} | {p95:.2f} | {p99:.2f} | "
                f"{agg(c, 'rps'):.0f} | {sp_txt}{mark} | " + " | ".join(d) + " |"
            )
    print()

# --- transport, one shape at a time ----------------------------------------
print("## Transport at fixed shape (p99 ms)\n")
print("| payload | arm | http | grpc | grpc - http | grpc / http |")
print("|---|---|---|---|---|---|")
for payload in PAYLOADS:
    for arm in ARMS:
        if arm == "monolith":
            continue
        h, g = (agg(cell(arm, t, payload), "p99_ms") for t in TRANSPORTS)
        if h != h or g != g:
            continue
        print(
            f"| {payload} | {arm} | {h:.2f} | {g:.2f} | {g - h:+.2f} | {g / h:.2f}x |"
        )
print()

# --- decomposition ----------------------------------------------------------
print("## Decomposition: serial sum vs slowest-of-N\n")
print(
    "Per-topology transport floor is an empty request through the identical "
    "call graph. The one-hop floor is `serial1`; the serial prediction for "
    "depth D is D x that, the fanout prediction for width W is the same "
    "one-hop floor (all W branches are identical, so slowest-of-N is one "
    "branch). `bff` is depth 2 on each of 3 concurrent branches.\n"
)
print(
    "| arm | transport | measured floor p50 | measured floor p99 | "
    "predicted p99 | model | measured / predicted |"
)
print("|---|---|---|---|---|---|---|")
MODEL = {
    "serial1": ("serial sum", 1, 1),
    "serial3": ("serial sum", 3, 1),
    "serial5": ("serial sum", 5, 1),
    "fanout3": ("slowest-of-3", 1, 3),
    "fanout5": ("slowest-of-5", 1, 5),
    "bff": ("slowest-of-3 of serial sum 2", 2, 3),
}
for transport in TRANSPORTS:
    unit = floor_ms("serial1", transport)
    for arm in ARMS:
        if arm == "monolith":
            continue
        name, depth, _ = MODEL[arm]
        m50, m99 = floor_ms(arm, transport, "p50_ms"), floor_ms(arm, transport)
        if m99 != m99:
            continue
        pred = depth * unit
        print(
            f"| {arm} | {transport} | {m50:.3f} | {m99:.3f} | {pred:.3f} | "
            f"{name} | {m99 / pred:.2f}x |"
        )
print()
print(
    "| arm | transport | payload | measured e2e p99 | monolith p99 | "
    "shape cost p99 | floor of this shape | shape cost / floor |"
)
print("|---|---|---|---|---|---|---|---|")
for transport in TRANSPORTS:
    for payload in PAYLOADS:
        b99 = agg(cell("monolith", "none", payload), "p99_ms")
        for arm in ARMS:
            if arm == "monolith":
                continue
            c = cell(arm, transport, payload)
            if not c:
                continue
            p99 = agg(c, "p99_ms")
            fl = floor_ms(arm, transport)
            print(
                f"| {arm} | {transport} | {payload} | {p99:.2f} | {b99:.2f} | "
                f"{p99 - b99:+.2f} | {fl:.2f} | {(p99 - b99) / fl:.2f}x |"
            )
print()

# --- total work held constant ----------------------------------------------
print("## Response bytes on the wire (k6 data_received / http_reqs)\n")
print("| payload | arm | transport | bytes/response | vs monolith |")
print("|---|---|---|---|---|")
for payload in PAYLOADS:
    base = bytes_per_resp(cell("monolith", "none", payload))
    for arm in ARMS:
        for transport in ["none"] if arm == "monolith" else TRANSPORTS:
            c = cell(arm, transport, payload)
            if not c:
                continue
            b = bytes_per_resp(c)
            dev = b / base - 1
            mark = ""
            if abs(dev) > BYTES_FLAG:
                mark = " !"
                flags.append(
                    f"byte divergence: {arm}/{transport}/{payload} "
                    f"{b:.0f} bytes/response, {dev * 100:+.1f}% vs monolith"
                )
            print(
                f"| {payload} | {arm} | {transport} | {b:.0f} | {dev * 100:+.2f}%{mark} |"
            )
print()

print("## Flags\n")
if flags:
    for f in sorted(set(flags)):
        print(f"- {f}")
else:
    print(
        f"None. No cell's kept reps disagreed by more than {SPREAD_FLAG * 100:.0f}% "
        f"on p99, and no arm's response bytes diverged from the monolith by more "
        f"than {BYTES_FLAG * 100:.0f}%."
    )
print()
dropped = sum(r.get("dropped", 0) for r in rows)
failed = sum(r["failed"] for r in rows)
print(f"Dropped iterations across all kept reps: {dropped}. Failed requests: {failed}.")
