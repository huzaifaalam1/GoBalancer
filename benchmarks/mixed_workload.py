# Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
# Course: CSC 372 - Comparative Programming Languages
# Assignment: Final Project - GoBalancer
# Institution: University of Arizona
# Instructor: Prof. Lester I. McCann
# Graduate TA: Muhammad Bilal
# Undergraduate TAs: Hansen Pranata, Claire Srodawa
# Due date: December 7, 2026
# File: benchmarks/mixed_workload.py
#
# Description: Runs concurrent mixed-delay HTTP requests and reports throughput, successful-request latency percentiles and backend distribution.
# Operational requirements: Python 3 standard library; run against the local balancer on port 8080.
# Known limitations: Results depend on the host, running servers and selected routing algorithm.

import concurrent.futures
import http.client
import json
import random
import time
from collections import Counter

# Concurrent worker count.
WORKERS = 50
# Nominal requests per worker; delay list supplies the actual count.
REQUESTS_PER_WORKER = 40


def worker(worker_id):
    """Run 40 mixed-delay requests (IN: worker_id, random seed).

    Pre: local proxy is running. Post: connection is closed.
    Return: list of (elapsed milliseconds, status, backend) tuples.
    """
    # Mixed short and long work durations in milliseconds.
    delays = [10] * 32 + [100] * 8
    random.Random(worker_id).shuffle(delays)

    # Reusable http connection for one worker.
    conn = http.client.HTTPConnection(
        "127.0.0.1", 8080, timeout=10
    )

    # Recorded latency, status and backend tuples.
    results = []

    try:
        for delay in delays:
            # Start time used for duration measurement.
            started = time.perf_counter()

            try:
                conn.request("GET", f"/work?delay={delay}")
                # Http response returned by the proxy.
                response = conn.getresponse()
                # Response body bytes.
                body = response.read()

                # Request latency in milliseconds.
                elapsed = (
                    time.perf_counter() - started
                ) * 1000

                # Responding backend name or failure label.
                server = (
                    json.loads(body)["server"]
                    if response.status == 200
                    else "failed"
                )

                results.append(
                    (elapsed, response.status, server)
                )

            except Exception:
                # Request latency in milliseconds.
                elapsed = (
                    time.perf_counter() - started
                ) * 1000

                results.append((elapsed, 0, "failed"))
                conn.close()

    finally:
        conn.close()

    return results


# Start time used for duration measurement.
started = time.perf_counter()

with concurrent.futures.ThreadPoolExecutor(
    max_workers=WORKERS
) as executor:
    # Recorded latency, status and backend tuples.
    results = [
        result
        for batch in executor.map(worker, range(WORKERS))
        for result in batch
    ]

# Total benchmark runtime in seconds.
duration = time.perf_counter() - started

# Records with http 200 status.
successful = [r for r in results if r[1] == 200]
# Sorted successful-request durations in milliseconds.
latencies = sorted(r[0] for r in successful)


def percentile(p):
    """Return nearest-rank latency (IN: fractional percentile p).

    Pre: latencies is sorted and nonempty; 0 <= p <= 1.
    Post: latencies is unchanged. Return: latency in milliseconds.
    """
    # Nearest-rank position in sorted latency values.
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
