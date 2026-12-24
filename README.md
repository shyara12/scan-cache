# Scan Cache

Can a cache protect frequently read pages without classifying visitors?
Use Go 1.22+ and run `go run .` or `go test ./...`.

Replay 50,000 seeded reader requests, adding 0 to 10 automated reads per
ten reader requests. One workload walks fresh keys, another loops over
12 documents. Compare LRU and [SIEVE](https://www.usenix.org/conference/nsdi24/presentation/zhang-yazhuo)
with 128 equal-sized slots. The reader flag is used only for measurement.
Divide `ReaderHits` by 50,000 for reader hit rate. `Origin` includes all misses.

This is a trace simulator, not a CDN or bot detector. No real traffic, byte
costs, expiry, latency, or learned policy. A fair next comparison needs
variable sizes and the same byte budget for every policy.
