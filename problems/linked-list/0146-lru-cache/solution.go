// Package lrucache: LeetCode 146. lru-cache
// https://leetcode.com/problems/lru-cache/
package lrucache

type LRUCache struct {
	pointer  map[int]*Node
	capacity int
	oldest   *Node
	newest   *Node
}

type Node struct {
	key  int
	val  int
	next *Node
	prev *Node
}

func Constructor(capacity int) LRUCache {
	pointer := make(map[int]*Node)
	return LRUCache{pointer: pointer, capacity: capacity}
}

func (this *LRUCache) Get(key int) int {
	node, ok := this.pointer[key]
	if !ok {
		return -1
	}
	this.remove(node)
	this.addNewest(node)
	return node.val
}

func (this *LRUCache) Put(key int, value int) {
	node, ok := this.pointer[key]
	if ok {
		node.val = value
		this.remove(node)
		this.addNewest(node)
		return
	}

	if len(this.pointer) == this.capacity {
		old := this.oldest
		this.remove(old)
		delete(this.pointer, old.key)
	}

	newNode := &Node{key: key, val: value}
	this.addNewest(newNode)
	this.pointer[key] = newNode
}

func (this *LRUCache) remove(node *Node) {
	prev := node.prev
	next := node.next

	if prev == nil {
		this.oldest = next
	} else {
		prev.next = next
	}

	if next == nil {
		this.newest = prev
	} else {
		next.prev = prev
	}
}

func (this *LRUCache) addNewest(node *Node) {
	if this.newest == nil {
		this.oldest = node
	} else {
		prev := this.newest
		node.prev = prev
		prev.next = node
	}
	this.newest = node
	node.next = nil
}
