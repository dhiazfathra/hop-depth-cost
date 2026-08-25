# Results

Reps kept per cell: 3 (rep 1 discarded as warm-up). Executor: constant-arrival-rate, open loop.

Arrival rate: small 1500/s, medium 300/s, large 20/s.

Per payload class: small 20s x 64-256 VUs; medium 30s x 32-128 VUs; large 90s x 16-64 VUs.

## Shape at fixed transport: http

| payload | arm      | p50 ms | p95 ms | p99 ms | RPS  | p99 spread | dp50 ms | dp50 % | dp99 ms | dp99 % |
| ------- | -------- | ------ | ------ | ------ | ---- | ---------- | ------- | ------ | ------- | ------ |
| small   | monolith | 0.68   | 6.78   | 11.52  | 1500 | 2%         | --      | --     | --      | --     |
| small   | serial1  | 0.86   | 7.06   | 12.07  | 1498 | 10%        | +0.19   | +28%   | +0.55   | +5%    |
| small   | serial3  | 0.98   | 2.63   | 5.26   | 1499 | 6%         | +0.30   | +45%   | -6.26   | -54%   |
| small   | serial5  | 1.10   | 3.46   | 6.35   | 1497 | 11%        | +0.42   | +63%   | -5.17   | -45%   |
| small   | fanout3  | 1.11   | 5.00   | 11.05  | 1498 | 22% !      | +0.44   | +65%   | -0.47   | -4%    |
| small   | fanout5  | 1.11   | 3.75   | 7.35   | 1497 | 19%        | +0.44   | +65%   | -4.17   | -36%   |
| small   | bff      | 1.14   | 3.88   | 7.54   | 1498 | 25% !      | +0.46   | +68%   | -3.98   | -35%   |
| medium  | monolith | 1.52   | 7.02   | 11.12  | 300  | 7%         | --      | --     | --      | --     |
| medium  | serial1  | 1.65   | 6.50   | 11.51  | 300  | 7%         | +0.13   | +9%    | +0.38   | +3%    |
| medium  | serial3  | 3.16   | 7.46   | 10.98  | 300  | 11%        | +1.65   | +109%  | -0.15   | -1%    |
| medium  | serial5  | 4.96   | 10.47  | 16.52  | 300  | 29% !      | +3.44   | +227%  | +5.39   | +48%   |
| medium  | fanout3  | 1.64   | 6.86   | 13.12  | 300  | 4%         | +0.12   | +8%    | +2.00   | +18%   |
| medium  | fanout5  | 1.83   | 5.56   | 9.20   | 300  | 33% !      | +0.32   | +21%   | -1.92   | -17%   |
| medium  | bff      | 2.51   | 7.21   | 11.27  | 300  | 20% !      | +1.00   | +66%   | +0.14   | +1%    |
| large   | monolith | 16.07  | 28.47  | 36.95  | 20   | 13%        | --      | --     | --      | --     |
| large   | serial1  | 18.63  | 27.39  | 33.71  | 20   | 14%        | +2.57   | +16%   | -3.24   | -9%    |
| large   | serial3  | 36.23  | 45.35  | 51.63  | 20   | 13%        | +20.17  | +126%  | +14.69  | +40%   |
| large   | serial5  | 55.36  | 66.69  | 73.53  | 20   | 7%         | +39.29  | +245%  | +36.58  | +99%   |
| large   | fanout3  | 16.40  | 28.83  | 35.97  | 20   | 7%         | +0.34   | +2%    | -0.98   | -3%    |
| large   | fanout5  | 17.39  | 28.71  | 35.50  | 20   | 7%         | +1.33   | +8%    | -1.45   | -4%    |
| large   | bff      | 18.29  | 26.22  | 32.09  | 20   | 6%         | +2.23   | +14%   | -4.86   | -13%   |

## Shape at fixed transport: grpc

| payload | arm      | p50 ms | p95 ms | p99 ms | RPS  | p99 spread | dp50 ms | dp50 % | dp99 ms | dp99 % |
| ------- | -------- | ------ | ------ | ------ | ---- | ---------- | ------- | ------ | ------- | ------ |
| small   | monolith | 0.68   | 6.78   | 11.52  | 1500 | 2%         | --      | --     | --      | --     |
| small   | serial1  | 0.88   | 7.13   | 11.63  | 1499 | 10%        | +0.21   | +31%   | +0.11   | +1%    |
| small   | serial3  | 0.95   | 2.73   | 7.19   | 1496 | 93% !      | +0.27   | +40%   | -4.33   | -38%   |
| small   | serial5  | 1.21   | 3.30   | 6.14   | 1498 | 10%        | +0.54   | +79%   | -5.38   | -47%   |
| small   | fanout3  | 1.00   | 2.55   | 4.24   | 1498 | 10%        | +0.32   | +48%   | -7.28   | -63%   |
| small   | fanout5  | 1.13   | 3.58   | 6.29   | 1498 | 3%         | +0.46   | +67%   | -5.23   | -45%   |
| small   | bff      | 1.14   | 3.68   | 6.52   | 1498 | 22% !      | +0.46   | +69%   | -5.00   | -43%   |
| medium  | monolith | 1.52   | 7.02   | 11.12  | 300  | 7%         | --      | --     | --      | --     |
| medium  | serial1  | 1.41   | 7.15   | 11.25  | 300  | 14%        | -0.10   | -7%    | +0.12   | +1%    |
| medium  | serial3  | 1.91   | 6.27   | 11.20  | 300  | 9%         | +0.39   | +26%   | +0.08   | +1%    |
| medium  | serial5  | 2.52   | 5.37   | 8.06   | 300  | 6%         | +1.01   | +66%   | -3.06   | -28%   |
| medium  | fanout3  | 1.46   | 7.32   | 13.15  | 300  | 6%         | -0.05   | -4%    | +2.03   | +18%   |
| medium  | fanout5  | 1.69   | 6.30   | 11.07  | 300  | 11%        | +0.18   | +12%   | -0.05   | -0%    |
| medium  | bff      | 1.80   | 5.37   | 8.55   | 300  | 8%         | +0.29   | +19%   | -2.58   | -23%   |
| large   | monolith | 16.07  | 28.47  | 36.95  | 20   | 13%        | --      | --     | --      | --     |
| large   | serial1  | 16.22  | 27.96  | 35.59  | 20   | 10%        | +0.15   | +1%    | -1.36   | -4%    |
| large   | serial3  | 17.24  | 27.67  | 37.18  | 20   | 21% !      | +1.17   | +7%    | +0.23   | +1%    |
| large   | serial5  | 20.47  | 27.60  | 31.88  | 20   | 3%         | +4.40   | +27%   | -5.07   | -14%   |
| large   | fanout3  | 16.64  | 27.13  | 35.02  | 20   | 14%        | +0.57   | +4%    | -1.93   | -5%    |
| large   | fanout5  | 16.63  | 26.60  | 33.65  | 20   | 8%         | +0.57   | +4%    | -3.30   | -9%    |
| large   | bff      | 16.76  | 28.43  | 35.31  | 20   | 3%         | +0.69   | +4%    | -1.64   | -4%    |

## Transport at fixed shape (p99 ms)

| payload | arm     | http  | grpc  | grpc - http | grpc / http |
| ------- | ------- | ----- | ----- | ----------- | ----------- |
| small   | serial1 | 12.07 | 11.63 | -0.44       | 0.96x       |
| small   | serial3 | 5.26  | 7.19  | +1.94       | 1.37x       |
| small   | serial5 | 6.35  | 6.14  | -0.21       | 0.97x       |
| small   | fanout3 | 11.05 | 4.24  | -6.81       | 0.38x       |
| small   | fanout5 | 7.35  | 6.29  | -1.05       | 0.86x       |
| small   | bff     | 7.54  | 6.52  | -1.02       | 0.86x       |
| medium  | serial1 | 11.51 | 11.25 | -0.26       | 0.98x       |
| medium  | serial3 | 10.98 | 11.20 | +0.23       | 1.02x       |
| medium  | serial5 | 16.52 | 8.06  | -8.46       | 0.49x       |
| medium  | fanout3 | 13.12 | 13.15 | +0.03       | 1.00x       |
| medium  | fanout5 | 9.20  | 11.07 | +1.87       | 1.20x       |
| medium  | bff     | 11.27 | 8.55  | -2.72       | 0.76x       |
| large   | serial1 | 33.71 | 35.59 | +1.88       | 1.06x       |
| large   | serial3 | 51.63 | 37.18 | -14.45      | 0.72x       |
| large   | serial5 | 73.53 | 31.88 | -41.65      | 0.43x       |
| large   | fanout3 | 35.97 | 35.02 | -0.95       | 0.97x       |
| large   | fanout5 | 35.50 | 33.65 | -1.85       | 0.95x       |
| large   | bff     | 32.09 | 35.31 | +3.21       | 1.10x       |

## Decomposition: serial sum vs slowest-of-N

Per-topology transport floor is an empty request through the identical call graph. The one-hop floor is `serial1`; the serial prediction for depth D is D x that, the fanout prediction for width W is the same one-hop floor (all W branches are identical, so slowest-of-N is one branch). `bff` is depth 2 on each of 3 concurrent branches.

| arm     | transport | measured floor p50 | measured floor p99 | predicted p99 | model                        | measured / predicted |
| ------- | --------- | ------------------ | ------------------ | ------------- | ---------------------------- | -------------------- |
| serial1 | http      | 0.783              | 8.262              | 8.262         | serial sum                   | 1.00x                |
| serial3 | http      | 1.199              | 9.461              | 24.787        | serial sum                   | 0.38x                |
| serial5 | http      | 1.336              | 11.905             | 41.312        | serial sum                   | 0.29x                |
| fanout3 | http      | 1.186              | 12.265             | 8.262         | slowest-of-3                 | 1.48x                |
| fanout5 | http      | 1.163              | 10.159             | 8.262         | slowest-of-5                 | 1.23x                |
| bff     | http      | 1.174              | 10.618             | 16.525        | slowest-of-3 of serial sum 2 | 0.64x                |
| serial1 | grpc      | 0.870              | 8.542              | 8.542         | serial sum                   | 1.00x                |
| serial3 | grpc      | 1.283              | 9.090              | 25.625        | serial sum                   | 0.35x                |
| serial5 | grpc      | 1.346              | 11.740             | 42.708        | serial sum                   | 0.27x                |
| fanout3 | grpc      | 1.209              | 9.499              | 8.542         | slowest-of-3                 | 1.11x                |
| fanout5 | grpc      | 1.213              | 10.866             | 8.542         | slowest-of-5                 | 1.27x                |
| bff     | grpc      | 1.033              | 11.346             | 17.083        | slowest-of-3 of serial sum 2 | 0.66x                |

| arm     | transport | payload | measured e2e p99 | monolith p99 | shape cost p99 | floor of this shape | shape cost / floor |
| ------- | --------- | ------- | ---------------- | ------------ | -------------- | ------------------- | ------------------ |
| serial1 | http      | small   | 12.07            | 11.52        | +0.55          | 8.26                | 0.07x              |
| serial3 | http      | small   | 5.26             | 11.52        | -6.26          | 9.46                | -0.66x             |
| serial5 | http      | small   | 6.35             | 11.52        | -5.17          | 11.91               | -0.43x             |
| fanout3 | http      | small   | 11.05            | 11.52        | -0.47          | 12.26               | -0.04x             |
| fanout5 | http      | small   | 7.35             | 11.52        | -4.17          | 10.16               | -0.41x             |
| bff     | http      | small   | 7.54             | 11.52        | -3.98          | 10.62               | -0.37x             |
| serial1 | http      | medium  | 11.51            | 11.12        | +0.38          | 8.26                | 0.05x              |
| serial3 | http      | medium  | 10.98            | 11.12        | -0.15          | 9.46                | -0.02x             |
| serial5 | http      | medium  | 16.52            | 11.12        | +5.39          | 11.91               | 0.45x              |
| fanout3 | http      | medium  | 13.12            | 11.12        | +2.00          | 12.26               | 0.16x              |
| fanout5 | http      | medium  | 9.20             | 11.12        | -1.92          | 10.16               | -0.19x             |
| bff     | http      | medium  | 11.27            | 11.12        | +0.14          | 10.62               | 0.01x              |
| serial1 | http      | large   | 33.71            | 36.95        | -3.24          | 8.26                | -0.39x             |
| serial3 | http      | large   | 51.63            | 36.95        | +14.69         | 9.46                | 1.55x              |
| serial5 | http      | large   | 73.53            | 36.95        | +36.58         | 11.91               | 3.07x              |
| fanout3 | http      | large   | 35.97            | 36.95        | -0.98          | 12.26               | -0.08x             |
| fanout5 | http      | large   | 35.50            | 36.95        | -1.45          | 10.16               | -0.14x             |
| bff     | http      | large   | 32.09            | 36.95        | -4.86          | 10.62               | -0.46x             |
| serial1 | grpc      | small   | 11.63            | 11.52        | +0.11          | 8.54                | 0.01x              |
| serial3 | grpc      | small   | 7.19             | 11.52        | -4.33          | 9.09                | -0.48x             |
| serial5 | grpc      | small   | 6.14             | 11.52        | -5.38          | 11.74               | -0.46x             |
| fanout3 | grpc      | small   | 4.24             | 11.52        | -7.28          | 9.50                | -0.77x             |
| fanout5 | grpc      | small   | 6.29             | 11.52        | -5.23          | 10.87               | -0.48x             |
| bff     | grpc      | small   | 6.52             | 11.52        | -5.00          | 11.35               | -0.44x             |
| serial1 | grpc      | medium  | 11.25            | 11.12        | +0.12          | 8.54                | 0.01x              |
| serial3 | grpc      | medium  | 11.20            | 11.12        | +0.08          | 9.09                | 0.01x              |
| serial5 | grpc      | medium  | 8.06             | 11.12        | -3.06          | 11.74               | -0.26x             |
| fanout3 | grpc      | medium  | 13.15            | 11.12        | +2.03          | 9.50                | 0.21x              |
| fanout5 | grpc      | medium  | 11.07            | 11.12        | -0.05          | 10.87               | -0.00x             |
| bff     | grpc      | medium  | 8.55             | 11.12        | -2.58          | 11.35               | -0.23x             |
| serial1 | grpc      | large   | 35.59            | 36.95        | -1.36          | 8.54                | -0.16x             |
| serial3 | grpc      | large   | 37.18            | 36.95        | +0.23          | 9.09                | 0.03x              |
| serial5 | grpc      | large   | 31.88            | 36.95        | -5.07          | 11.74               | -0.43x             |
| fanout3 | grpc      | large   | 35.02            | 36.95        | -1.93          | 9.50                | -0.20x             |
| fanout5 | grpc      | large   | 33.65            | 36.95        | -3.30          | 10.87               | -0.30x             |
| bff     | grpc      | large   | 35.31            | 36.95        | -1.64          | 11.35               | -0.14x             |

## Response bytes on the wire (k6 data_received / http_reqs)

| payload | arm      | transport | bytes/response | vs monolith |
| ------- | -------- | --------- | -------------- | ----------- |
| small   | monolith | none      | 1389           | +0.00%      |
| small   | serial1  | http      | 1389           | +0.00%      |
| small   | serial1  | grpc      | 1389           | +0.00%      |
| small   | serial3  | http      | 1389           | +0.00%      |
| small   | serial3  | grpc      | 1389           | +0.00%      |
| small   | serial5  | http      | 1389           | +0.00%      |
| small   | serial5  | grpc      | 1389           | +0.00%      |
| small   | fanout3  | http      | 1389           | +0.00%      |
| small   | fanout3  | grpc      | 1389           | +0.00%      |
| small   | fanout5  | http      | 1389           | +0.00%      |
| small   | fanout5  | grpc      | 1389           | +0.00%      |
| small   | bff      | http      | 1389           | +0.00%      |
| small   | bff      | grpc      | 1389           | +0.00%      |
| medium  | monolith | none      | 54380          | +0.00%      |
| medium  | serial1  | http      | 54380          | +0.00%      |
| medium  | serial1  | grpc      | 54380          | +0.00%      |
| medium  | serial3  | http      | 54380          | +0.00%      |
| medium  | serial3  | grpc      | 54380          | +0.00%      |
| medium  | serial5  | http      | 54380          | +0.00%      |
| medium  | serial5  | grpc      | 54380          | +0.00%      |
| medium  | fanout3  | http      | 54380          | +0.00%      |
| medium  | fanout3  | grpc      | 54380          | +0.00%      |
| medium  | fanout5  | http      | 54380          | +0.00%      |
| medium  | fanout5  | grpc      | 54380          | +0.00%      |
| medium  | bff      | http      | 54380          | +0.00%      |
| medium  | bff      | grpc      | 54380          | +0.00%      |
| large   | monolith | none      | 1086325        | +0.00%      |
| large   | serial1  | http      | 1086325        | +0.00%      |
| large   | serial1  | grpc      | 1086325        | +0.00%      |
| large   | serial3  | http      | 1086325        | +0.00%      |
| large   | serial3  | grpc      | 1086325        | +0.00%      |
| large   | serial5  | http      | 1086325        | +0.00%      |
| large   | serial5  | grpc      | 1086325        | +0.00%      |
| large   | fanout3  | http      | 1086325        | +0.00%      |
| large   | fanout3  | grpc      | 1086325        | +0.00%      |
| large   | fanout5  | http      | 1086325        | +0.00%      |
| large   | fanout5  | grpc      | 1086325        | +0.00%      |
| large   | bff      | http      | 1086325        | +0.00%      |
| large   | bff      | grpc      | 1086325        | +0.00%      |

## Flags

- rep disagreement: bff/grpc/small p99 spread 22% across kept reps
- rep disagreement: bff/http/medium p99 spread 20% across kept reps
- rep disagreement: bff/http/small p99 spread 25% across kept reps
- rep disagreement: fanout3/http/small p99 spread 22% across kept reps
- rep disagreement: fanout5/http/medium p99 spread 33% across kept reps
- rep disagreement: serial3/grpc/large p99 spread 21% across kept reps
- rep disagreement: serial3/grpc/small p99 spread 93% across kept reps
- rep disagreement: serial5/http/medium p99 spread 29% across kept reps

Dropped iterations across all kept reps: 1567. Failed requests: 0.
