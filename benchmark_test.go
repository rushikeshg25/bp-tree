package main

import "testing"

// Each iteration is a batch with the same seed and sizes as bp-tree-blood.
// Generate the keys before timing so both tree implementations do identical work.
func BenchmarkTree(b *testing.B) {
	const n = 100_000
	keys := make([]int, 4*n)
	state := int64(42)
	for i := range keys {
		state = state * 48271 % 2147483647
		keys[i] = int(state%200000) - 100000
	}

	build := func(values []int) *BPlusTree {
		tree := NewBPlusTree()
		for _, key := range values {
			tree.Insert(key)
		}
		return tree
	}

	b.Run("Insert100K", func(b *testing.B) {
		for b.Loop() {
			build(keys[:n])
		}
	})
	b.Run("Search300K", func(b *testing.B) {
		tree := build(keys[:n])
		for b.Loop() {
			for _, key := range keys[n:] {
				tree.Search(key)
			}
		}
	})
	b.Run("Range50K", func(b *testing.B) {
		tree := build(keys[:n])
		for b.Loop() {
			for _, key := range keys[n : n+50_000] {
				tree.Range(key, key+63)
			}
		}
	})
	b.Run("Delete128", func(b *testing.B) {
		for b.Loop() {
			b.StopTimer()
			tree := build(keys[:4096])
			b.StartTimer()
			for _, key := range keys[:128] {
				if !tree.Delete(key) {
					b.Fatal("missing key", key)
				}
			}
		}
	})
}
