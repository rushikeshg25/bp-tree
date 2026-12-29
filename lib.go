package main

import "fmt"

const ORDER = 3
const noNext = -1

// Node stores up to ORDER keys. Internal nodes use count+1 child indices.
// Leaves store all occurrences and link to the next leaf in sorted order.
type Node struct {
	keys     [ORDER]int
	children [ORDER + 1]int
	count    int
	next     int
	isLeaf   bool
}

// BPlusTree owns all nodes. Indices stay valid when append moves the slice.
type BPlusTree struct {
	nodes []Node
	root  int
}

func NewBPlusTree() *BPlusTree {
	tree := &BPlusTree{}
	tree.reset(1)
	return tree
}

func (t *BPlusTree) reset(capacity int) {
	t.nodes = make([]Node, 1, capacity)
	t.nodes[0] = Node{isLeaf: true, next: noNext}
	t.root = 0
}

// Follow equality right for point lookups and inserts. A lower bound must
// go left on equality because duplicates can straddle a separator.
func (n *Node) childSlot(key int, equalRight bool) int {
	i := 0
	for i < n.count && (n.keys[i] < key || (equalRight && n.keys[i] == key)) {
		i++
	}
	return i
}

func (t *BPlusTree) Insert(key int) {
	if len(t.nodes) == 0 {
		t.reset(1)
	}
	if t.nodes[t.root].count == ORDER {
		parent := Node{}
		parent.children[0] = t.root
		t.root = len(t.nodes)
		t.nodes = append(t.nodes, parent)
		t.splitChild(t.root, 0)
	}

	id := t.root
	for !t.nodes[id].isLeaf {
		pos := t.nodes[id].childSlot(key, true)
		child := t.nodes[id].children[pos]
		if t.nodes[child].count == ORDER {
			t.splitChild(id, pos)
			if key >= t.nodes[id].keys[pos] {
				pos++
			}
		}
		id = t.nodes[id].children[pos]
	}

	leaf := &t.nodes[id]
	i := leaf.count
	for i > 0 && leaf.keys[i-1] >= key {
		leaf.keys[i] = leaf.keys[i-1]
		i--
	}
	leaf.keys[i] = key
	leaf.count++
}

// splitChild splits a full child before descending into it.
func (t *BPlusTree) splitChild(parent, pos int) {
	rightID := len(t.nodes)
	t.nodes = append(t.nodes, Node{})
	// Take pointers only after the append that may reallocate t.nodes.
	p := &t.nodes[parent]
	left := &t.nodes[p.children[pos]]
	right := &t.nodes[rightID]
	mid := ORDER / 2
	separator := left.keys[mid]
	right.isLeaf = left.isLeaf
	if left.isLeaf {
		// The separator stays in the right leaf as a data key.
		right.count = copy(right.keys[:], left.keys[mid:])
		right.next = left.next
		left.next = rightID
	} else {
		// Internal nodes move the separator up to the parent.
		right.count = copy(right.keys[:], left.keys[mid+1:])
		copy(right.children[:], left.children[mid+1:])
	}
	left.count = mid

	copy(p.keys[pos+1:], p.keys[pos:p.count])
	copy(p.children[pos+2:], p.children[pos+1:p.count+1])
	p.keys[pos] = separator
	p.children[pos+1] = rightID
	p.count++
}

func (t *BPlusTree) findLeaf(key int, equalRight bool) int {
	id := t.root
	for !t.nodes[id].isLeaf {
		n := &t.nodes[id]
		id = n.children[n.childSlot(key, equalRight)]
	}
	return id
}

// Search reports whether the key occurs in the tree.
func (t *BPlusTree) Search(key int) bool {
	if len(t.nodes) == 0 {
		return false
	}
	leaf := &t.nodes[t.findLeaf(key, true)]
	for _, k := range leaf.keys[:leaf.count] {
		if k == key {
			return true
		}
	}
	return false
}

// PrintTree prints the tree structure for debugging.
func (t *BPlusTree) PrintTree() {
	if len(t.nodes) > 0 {
		t.printNode(t.root, 0)
	}
}

func (t *BPlusTree) printNode(id, level int) {
	n := &t.nodes[id]
	fmt.Printf("Level %d: Keys: %v ", level, n.keys[:n.count])
	if n.isLeaf {
		fmt.Printf("(Leaf)")
	}
	fmt.Println()
	if !n.isLeaf {
		for _, child := range n.children[:n.count+1] {
			t.printNode(child, level+1)
		}
	}
}

// Range returns owned keys in [low, high], including duplicates, in sorted order.
func (t *BPlusTree) Range(low, high int) []int {
	result := []int{}
	if len(t.nodes) == 0 || low > high {
		return result
	}
	for id := t.findLeaf(low, false); id != noNext; id = t.nodes[id].next {
		leaf := &t.nodes[id]
		for _, key := range leaf.keys[:leaf.count] {
			if key > high {
				return result
			}
			if key >= low {
				result = append(result, key)
			}
		}
	}
	return result
}

// Delete removes one occurrence and rebuilds the tree in O(n log n).
func (t *BPlusTree) Delete(key int) bool {
	if len(t.nodes) == 0 {
		return false
	}
	keys := []int{}
	found := false
	// Splits only add right siblings, so node zero remains the first leaf.
	for id := 0; id != noNext; id = t.nodes[id].next {
		leaf := &t.nodes[id]
		for _, k := range leaf.keys[:leaf.count] {
			if !found && k == key {
				found = true
				continue
			}
			keys = append(keys, k)
		}
	}
	if !found {
		return false
	}
	// A rebuild usually needs about as many nodes as the previous tree.
	// Reserve those slots up front to avoid copying the node slice as it grows.
	t.reset(len(t.nodes))
	for _, k := range keys {
		t.Insert(k)
	}
	return true
}
