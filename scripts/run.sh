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
VUS=${VUS:-128}
DURATION=${DURATION:-20s}
# Arrival rates calibrated so the monolith arm sustains them with no dropped
# iterations and no queue growth; see results/summary.md.
RATE_SMALL=${RATE_SMALL:-1500}
RATE_MEDIUM=${RATE_MEDIUM:-300}
RATE_LARGE=${RATE_LARGE:-20}
ARMS=${ARMS:-"monolith serial1 serial3 serial5 fanout3 fanout5 bff"}
PAYLOADS=${PAYLOADS:-"small medium large"}
LOCK=${LOCK:-/tmp/expbrief/benchlock.sh}
ME=hop-depth-cost
mkdir -p results/raw

limit_of() { case $1 in small) echo 4 ;; medium) echo 200 ;; large) echo 4000 ;; esac; }
rate_of() {
	case $1 in
	small) echo "$RATE_SMALL" ;;
	medium) echo "$RATE_MEDIUM" ;;
	large) echo "$RATE_LARGE" ;;
	esac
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
	k6run -e ARM="$arm" -e TRANSPORT="$transport" -e PAYLOAD="$payload" \
		-e LIMIT="$(limit_of "$payload")" -e RATE="$(rate_of "$payload")" \
		-e VUS="$VUS" -e DURATION="$DURATION" -e REP="$rep" \
		-e PATH_NAME=composed >"$out"
	[ -s "$out" ] || {
		rm -f "$out"
		echo "FAILED $arm/$transport/$payload rep$rep" >&2
		return 1
	}
	tr -d '\n ' <"$out" | head -c 320
	echo
}

# Per-topology transport floor: an empty request through the very same call
# graph, so the serial sum and the slowest-of-N can be built from measured
# per-hop and per-branch costs rather than assumed ones.
floor() { # arm transport
	local arm=$1 transport=$2
	local out="results/raw/floor_${arm}_${transport}.json"
	if [ -s "$out" ]; then return 0; fi
	k6run -e ARM="$arm" -e TRANSPORT="$transport" -e PAYLOAD=floor -e LIMIT=0 \
		-e RATE="$RATE_SMALL" -e VUS="$VUS" -e DURATION="${FLOOR_DURATION:-30s}" -e REP=1 \
		-e PATH_NAME=floor >"$out"
	[ -s "$out" ] || {
		rm -f "$out"
		echo "FAILED floor $arm/$transport" >&2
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
