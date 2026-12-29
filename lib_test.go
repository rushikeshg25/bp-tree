package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBPlusTreeInsert(t *testing.T) {
	tree := NewBPlusTree()

	// Test single insert
	tree.Insert(5)
	assert.True(t, tree.Search(5), "Should find key 5 after insertion")
	assert.False(t, tree.Search(10), "Should not find non-existent key")

	// Test multiple inserts
	values := []int{15, 25, 35, 45}
	for _, val := range values {
		tree.Insert(val)
		assert.True(t, tree.Search(val), "Should find key %d after insertion", val)
	}
}

func TestBPlusTreeSplitting(t *testing.T) {
	tree := NewBPlusTree()

	// Insert enough values to cause splitting
	values := []int{10, 20, 30, 40, 50}
	for _, val := range values {
		tree.Insert(val)
	}

	// Verify all values are still searchable after splits
	for _, val := range values {
		assert.True(t, tree.Search(val), "Should find key %d after tree splits", val)
	}
}

func TestBPlusTreeSearch(t *testing.T) {
	tree := NewBPlusTree()

	// Test searching in empty tree
	assert.False(t, tree.Search(1), "Should not find key in empty tree")

	// Insert some values
	insertValues := []int{5, 10, 15, 20, 25}
	for _, val := range insertValues {
		tree.Insert(val)
	}

	// Test successful searches
	for _, val := range insertValues {
		assert.True(t, tree.Search(val), "Should find inserted key %d", val)
	}

	// Test unsuccessful searches
	notPresentValues := []int{1, 7, 13, 22, 30}
	for _, val := range notPresentValues {
		assert.False(t, tree.Search(val), "Should not find key %d", val)
	}
}

func TestBPlusTreeOrder(t *testing.T) {
	tree := NewBPlusTree()

	// Insert values in random order
	values := []int{30, 10, 50, 20, 40}
	for _, val := range values {
		tree.Insert(val)
	}

	// These inputs are unique, so every node must be strictly ordered.
	for id := range tree.nodes {
		n := &tree.nodes[id]
		for i := 1; i < n.count; i++ {
			assert.Less(t, n.keys[i-1], n.keys[i], "node %d", id)
		}
	}
}

func TestBPlusTreeDuplicateInsert(t *testing.T) {
	tree := NewBPlusTree()

	// Insert same value multiple times
	for i := 0; i < 3; i++ {
		tree.Insert(10)
	}

	assert.True(t, tree.Search(10), "Should find key 10 after multiple insertions")
}

func TestBPlusTreeEdgeCases(t *testing.T) {
	tree := NewBPlusTree()

	// Test with extreme values
	extremeValues := []int{-1000, 1000, 0, -1, 1}
	for _, val := range extremeValues {
		tree.Insert(val)
		assert.True(t, tree.Search(val), "Should handle extreme value %d", val)
	}
}

func TestBPlusTreeSequentialInsert(t *testing.T) {
	tree := NewBPlusTree()

	// Insert sequential values
	for i := 1; i <= 10; i++ {
		tree.Insert(i)
		assert.True(t, tree.Search(i), "Should find sequential key %d", i)
	}
}

func TestBPlusTreeReverseInsert(t *testing.T) {
	tree := NewBPlusTree()

	// Insert values in reverse order
	for i := 10; i >= 1; i-- {
		tree.Insert(i)
		assert.True(t, tree.Search(i), "Should find reverse sequential key %d", i)
	}
}

func TestZeroValueAndRangeAcrossSplits(t *testing.T) {
	var tree BPlusTree
	assert.False(t, tree.Search(1))
	assert.False(t, tree.Delete(1))
	assert.Equal(t, []int{}, tree.Range(1, 5))
	tree.PrintTree()
	for key := 0; key < 100; key++ {
		tree.Insert(key)
	}
	for i := 0; i < 5; i++ {
		tree.Insert(90)
	}
	assert.Equal(t, []int{90, 90, 90, 90, 90, 90, 91}, tree.Range(90, 91))
}

func TestLeafLinksAfterGrowthAndRebuild(t *testing.T) {
	var tree BPlusTree
	// Force repeated slice growth, internal splits and equal separators.
	for i := 0; i < 4096; i++ {
		tree.Insert((i*37)%257 - 128)
	}

	check := func() {
		t.Helper()
		// Walk children in order, independently of the leaf links.
		previous, depth := noNext, -1
		seen := make([]bool, len(tree.nodes))
		var visit func(int, int) int
		visit = func(id, level int) int {
			if id < 0 || id >= len(seen) || seen[id] {
				t.Fatalf("invalid or repeated node %d", id)
			}
			seen[id] = true
			n := &tree.nodes[id]
			if n.count < 1 || n.count > ORDER {
				t.Fatalf("node %d has %d keys", id, n.count)
			}
			if n.isLeaf {
				if previous == noNext {
					assert.Equal(t, 0, id)
					depth = level
				} else {
					assert.Equal(t, id, tree.nodes[previous].next)
					assert.Equal(t, depth, level)
				}
				previous = id
				return n.keys[0]
			}
			minimum := visit(n.children[0], level+1)
			for i := 0; i < n.count; i++ {
				assert.Equal(t, n.keys[i], visit(n.children[i+1], level+1))
			}
			return minimum
		}
		visit(tree.root, 0)
		assert.Equal(t, noNext, tree.nodes[previous].next)
		assert.NotContains(t, seen, false)
	}
	check()
	assert.True(t, tree.Delete(0))
	check()
}

func TestRangeOwnershipAndReuse(t *testing.T) {
	tree := NewBPlusTree()
	for _, key := range []int{3, 3, -1, 7} {
		tree.Insert(key)
	}
	result := tree.Range(-1, 7)
	result[0] = 99
	assert.Equal(t, []int{-1, 3, 3, 7}, tree.Range(-1, 7))
	for _, key := range []int{3, -1, 7, 3} {
		assert.True(t, tree.Delete(key))
	}
	assert.Equal(t, []int{}, tree.Range(-1, 7))
	tree.Insert(42)
	assert.True(t, tree.Search(42))
	assert.Equal(t, []int{99, 3, 3, 7}, result)
}
