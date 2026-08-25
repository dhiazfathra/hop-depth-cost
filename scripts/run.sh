#!/usr/bin/env bash
# One command: build + seed (lock-free), then the WHOLE shape matrix and the
# per-topology transport floors inside a single exclusive benchmark-lock
# window. Re-run it to resume: any cell whose result file already exists is
# skipped, so a single failed cell can be deleted and re-measured on its own.
#
# Target a subset without touching the rest:
#   ARMS="serial5 bff" PAYLOADS=large ./scripts/run.sh
set -euo pipefail
cd "$(dirname "$0")/.."

REPS=${REPS:-4} # rep 1 is warm-up and is discarded at analysis time
# Arrival rates calibrated so the monolith arm sustains them with no dropped
# iterations and no queue growth; see results/summary.md. Durations are then
# set so every cell yields enough samples for a p99 to mean something: the
# large payload at 20/s needs 90s to put ~18 samples in the top percentile,
# where 20s put 4 there and the p99 became a coin flip on one transient stall.
RATE_SMALL=${RATE_SMALL:-1500}
RATE_MEDIUM=${RATE_MEDIUM:-300}
RATE_LARGE=${RATE_LARGE:-20}
# Floors are driven slower than the small-payload matrix on purpose: the
# widest arm multiplies one arrival into five downstream calls. See floor().
FLOOR_RATE=${FLOOR_RATE:-300}
DUR_SMALL=${DUR_SMALL:-20s}
DUR_MEDIUM=${DUR_MEDIUM:-30s}
DUR_LARGE=${DUR_LARGE:-90s}
# preAllocated:max VUs, sized to the payload. The ceiling is what stops a
# stall from cascading into an out-of-memory gateway.
VUS_SMALL=${VUS_SMALL:-64}
MAXVUS_SMALL=${MAXVUS_SMALL:-256}
VUS_MEDIUM=${VUS_MEDIUM:-32}
MAXVUS_MEDIUM=${MAXVUS_MEDIUM:-128}
VUS_LARGE=${VUS_LARGE:-16}
MAXVUS_LARGE=${MAXVUS_LARGE:-64}
ARMS=${ARMS:-"monolith serial1 serial3 serial5 fanout3 fanout5 bff"}
PAYLOADS=${PAYLOADS:-"small medium large"}
LOCK=${LOCK:-/tmp/expbrief/benchlock.sh}
ME=hop-depth-cost
mkdir -p results/raw

limit_of() { case $1 in small) echo 4 ;; medium) echo 200 ;; large) echo 4000 ;; esac }
rate_of() {
	case $1 in
	small) echo "$RATE_SMALL" ;;
	medium) echo "$RATE_MEDIUM" ;;
	large) echo "$RATE_LARGE" ;;
	esac
}
dur_of() {
	case $1 in
	small) echo "$DUR_SMALL" ;;
	medium) echo "$DUR_MEDIUM" ;;
	large) echo "$DUR_LARGE" ;;
	esac
}
vus_of() {
	case $1 in
	small) echo "$VUS_SMALL" ;;
	medium) echo "$VUS_MEDIUM" ;;
	large) echo "$VUS_LARGE" ;;
	esac
}
maxvus_of() {
	case $1 in
	small) echo "$MAXVUS_SMALL" ;;
	medium) echo "$MAXVUS_MEDIUM" ;;
	large) echo "$MAXVUS_LARGE" ;;
	esac
}

# A node that died under load must never masquerade as a measurement: the
# previous run silently recorded 401-of-401 failed requests as a p99 of 0.
healthy() {
	local p
	for p in 18081 18082 18083 18084; do
		curl -fsS --max-time 5 "http://127.0.0.1:$p/healthz" >/dev/null 2>&1 || return 1
	done
}
require_healthy() {
	healthy && return 0
	echo "UNHEALTHY before $*: restoring stack" >&2
	docker compose ps --format '{{.Service}} {{.State}} {{.Status}}' >&2
	docker compose up -d >/dev/null
	for _ in $(seq 60); do
		healthy && return 0
		sleep 1
	done
	echo "stack did not recover; aborting" >&2
	return 1
}
# monolith is the depth-0 baseline and has no transport dimension.
transports_of() { if [ "$1" = monolith ]; then echo none; else echo "http grpc"; fi; }

# ---- lock-free preparation -------------------------------------------------
docker compose up -d --build postgres
docker compose run --rm seed
docker compose up -d --build
for p in 18081 18082 18083 18084; do
	for _ in $(seq 60); do
		curl -fsS "http://127.0.0.1:$p/healthz" >/dev/null 2>&1 && break
		sleep 1
	done
done

# Assert against planted truth before spending an hour measuring: every arm
# must return byte-identical content to the monolith for the same key set.
go test ./bench -run TestArmsMatchMonolith -count=1

# ---- exclusive measurement window -----------------------------------------
if [ -x "$LOCK" ]; then
	got=""
	for _ in $(seq 1 8); do
		if "$LOCK" acquire "$ME"; then
			got=yes
			break
		fi
		echo "still queued: $("$LOCK" status); re-issuing acquire"
	done
	[ -n "$got" ] || {
		echo "lock not acquired after 8 attempts; re-run to resume"
		exit 1
	}
	release() { "$LOCK" release "$ME"; }
else
	echo "WARNING: $LOCK missing, measuring without the shared lock" >&2
	release() { :; }
fi

for _ in $(seq 1 30); do
	ps -eo args | grep -Ei '[k]6 run|[v]egeta|[w]rk |[b]akeoff' >/dev/null || break
	echo "foreign load generator still running; waiting"
	sleep 10
done

k6run() { # OUT env pre-set; remaining args are k6 env pairs
	docker compose run --rm -T "$@" k6 run --quiet /work/load/read.js 2>/dev/null
}

run() { # arm transport payload rep
	local arm=$1 transport=$2 payload=$3 rep=$4
	local out="results/raw/${arm}_${transport}_${payload}_rep${rep}.json"
	if [ -s "$out" ]; then
		echo "skip $out (already measured)"
		return 0
	fi
	require_healthy "$arm/$transport/$payload rep$rep" || return 1
	k6run -e ARM="$arm" -e TRANSPORT="$transport" -e PAYLOAD="$payload" \
		-e LIMIT="$(limit_of "$payload")" -e RATE="$(rate_of "$payload")" \
		-e VUS="$(vus_of "$payload")" -e MAXVUS="$(maxvus_of "$payload")" \
		-e DURATION="$(dur_of "$payload")" -e REP="$rep" \
		-e PATH_NAME=composed >"$out"
	[ -s "$out" ] || {
		rm -f "$out"
		echo "FAILED $arm/$transport/$payload rep$rep" >&2
		return 1
	}
	if python3 -c "import json,sys; d=json.load(open('$out')); sys.exit(0 if d['reqs'] and d['failed'] < d['reqs'] * 0.01 else 1)"; then
		tr -d '\n ' <"$out" | head -c 320
		echo
	else
		rm -f "$out"
		echo "FAILED $arm/$transport/$payload rep$rep: too many failed requests" >&2
		return 1
	fi
}

# Per-topology transport floor: an empty request through the very same call
# graph, so the serial sum and the slowest-of-N can be built from measured
# per-hop and per-branch costs rather than assumed ones.
floor() { # arm transport
	local arm=$1 transport=$2
	local out="results/raw/floor_${arm}_${transport}.json"
	if [ -s "$out" ]; then return 0; fi
	require_healthy "floor $arm/$transport" || return 1
	# A floor is driven at FLOOR_RATE, not at the small-payload matrix rate.
	# The request is empty but the call graph is not: a width-5 fanout turns
	# one arrival into five downstream pings, so 1500/s at the edge was
	# 7500/s inside and the "floor" was measuring saturation, not the graph.
	# The first run is a discarded warm-up, for the same reason rep 1 is
	# discarded in the matrix: dial, pool fill and first-touch page faults.
	k6run -e ARM="$arm" -e TRANSPORT="$transport" -e PAYLOAD=floor -e LIMIT=0 \
		-e RATE="$FLOOR_RATE" -e VUS="$VUS_MEDIUM" -e MAXVUS="$MAXVUS_MEDIUM" \
		-e DURATION="${FLOOR_WARMUP:-10s}" -e REP=1 \
		-e PATH_NAME=floor >/dev/null 2>&1 || true
	k6run -e ARM="$arm" -e TRANSPORT="$transport" -e PAYLOAD=floor -e LIMIT=0 \
		-e RATE="$FLOOR_RATE" -e VUS="$VUS_MEDIUM" -e MAXVUS="$MAXVUS_MEDIUM" \
		-e DURATION="${FLOOR_DURATION:-30s}" -e REP=2 \
		-e PATH_NAME=floor >"$out"
	[ -s "$out" ] || {
		rm -f "$out"
		echo "FAILED floor $arm/$transport" >&2
		return 1
	}
	# A floor that dropped iterations is saturation, not a floor. Refuse it
	# rather than let it become the denominator of every decomposition.
	python3 -c "import json,sys; d=json.load(open('$out')); r=d['reqs'] or 1; sys.exit(0 if d['failed']==0 and d['dropped'] <= r*0.005 else 1)" || {
		rm -f "$out"
		echo "FAILED floor $arm/$transport: dropped iterations, FLOOR_RATE too high" >&2
		return 1
	}
}

for arm in $ARMS; do
	for transport in $(transports_of "$arm"); do
		floor "$arm" "$transport"
	done
done

for rep in $(seq "$REPS"); do
	for payload in $PAYLOADS; do
		for arm in $ARMS; do
			for transport in $(transports_of "$arm"); do
				run "$arm" "$transport" "$payload" "$rep"
			done
		done
	done
done

release

# ---- lock-free analysis ----------------------------------------------------
if command -v prettier >/dev/null 2>&1; then
	python3 scripts/summarize.py | prettier --stdin-filepath summary.md >results/summary.md
else
	python3 scripts/summarize.py >results/summary.md
fi
cat results/summary.md

docker compose down -v
