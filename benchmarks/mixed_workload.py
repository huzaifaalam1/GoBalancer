import concurrent.futures
import http.client
import json
import random
import time
from collections import Counter

WORKERS = 50
REQUESTS_PER_WORKER = 40


def worker(worker_id):
    delays = [10] * 32 + [100] * 8
    random.Random(worker_id).shuffle(delays)

    conn = http.client.HTTPConnection(
        "127.0.0.1", 8080, timeout=10
    )

    results = []

    try:
        for delay in delays:
            started = time.perf_counter()

            try:
                conn.request("GET", f"/work?delay={delay}")
                response = conn.getresponse()
                body = response.read()

                elapsed = (
                    time.perf_counter() - started
                ) * 1000

                server = (
                    json.loads(body)["server"]
                    if response.status == 200
                    else "failed"
                )

                results.append(
                    (elapsed, response.status, server)
                )

            except Exception:
                elapsed = (
                    time.perf_counter() - started
                ) * 1000

                results.append((elapsed, 0, "failed"))
                conn.close()

    finally:
        conn.close()

    return results


started = time.perf_counter()

with concurrent.futures.ThreadPoolExecutor(
    max_workers=WORKERS
) as executor:
    results = [
        result
        for batch in executor.map(worker, range(WORKERS))
        for result in batch
    ]

duration = time.perf_counter() - started

successful = [r for r in results if r[1] == 200]
latencies = sorted(r[0] for r in successful)


def percentile(p):
    index = min(
        len(latencies) - 1,
        max(0, __import__("math").ceil(len(latencies) * p) - 1)
    )
    return latencies[index]


print(f"Total requests: {len(results)}")
print(f"Successful requests: {len(successful)}")
print(f"Failed requests: {len(results) - len(successful)}")
print(f"Duration: {duration:.3f}s")
print(f"Throughput: {len(successful) / duration:.2f} req/s")

if latencies:
    print(f"Mean latency: {sum(latencies) / len(latencies):.2f} ms")
    print(f"P50: {percentile(0.50):.2f} ms")
    print(f"P95: {percentile(0.95):.2f} ms")
    print(f"P99: {percentile(0.99):.2f} ms")
    print(f"Maximum latency: {max(latencies):.2f} ms")

print("\nBackend distribution:")

for server, count in sorted(
    Counter(r[2] for r in successful).items()
):
    print(f"{server}: {count}")
