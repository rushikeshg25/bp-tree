# B+ tree v1

An in-memory integer multiset with B+ tree insertion, splitting and lookup.

```go
tree := NewBPlusTree()
tree.Insert(3)
tree.Insert(3)
tree.Insert(7)
fmt.Println(tree.Search(3)) // true
fmt.Println(tree.Range(3, 7)) // [3 3 7]
tree.Delete(3) // removes one occurrence, returns true
```

Run the demo with `go run .` and verify it with `go test -race ./...`.

You can also start with `var tree BPlusTree`. Duplicate keys are retained. Range endpoints are inclusive. Inverted ranges return an empty slice, and modifying a result cannot change the tree. Missing deletes return false. Empty trees remain reusable.

## Node storage

The tree owns one slice of nodes. Each node has space for three keys and four child indices. The root, children and next-leaf links use indices that stay valid when the slice grows. Insertion splits full nodes on the way down. This avoids separate allocations for nodes, keys and child lists, though growing the slice can copy many bytes.

Search and insertion take O(log n) time amortized. A range scan descends to the lower bound, taking equality left to include duplicates, then follows leaf links. Returning k keys costs O(log n + k). A successful delete rebuilds the tree in O(n log n) time, initially reserving the previous node count. A missing delete still scans the leaves in O(n) time. The tree is single-threaded and in memory.

## Benchmarks

```sh
go test -run '^$' -bench '^BenchmarkTree$' -benchmem -count=5
```

[Each iteration](benchmark_test.go) measures a batch of 100,000 inserts, 300,000 point searches, 50,000 inclusive range scans or 128 successful deletes. Searches and scans use a tree built from the same 100,000 seeded inputs. Each delete batch starts with 4,096 keys. Input generation and setup are outside the timers. Go reports time, allocated bytes and allocation counts per batch.
