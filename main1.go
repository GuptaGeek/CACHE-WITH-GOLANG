package main

import "fmt"

type Node struct {
	Val   string
	Left  *Node
	Right *Node
}

type Queue struct {
	Head   *Node
	Tail   *Node
	Length int
}

type Hash map[string]*Node

type Cache struct {
	Queue    Queue
	Hash     Hash
	Capacity int
}

// ---------- Constructors ----------

func NewCache() Cache {
	return Cache{
		Queue:    NewQueue(),
		Hash:     make(Hash),
		Capacity: 4, // you can change this
	}
}

func NewQueue() Queue {
	head := &Node{}
	tail := &Node{}
	head.Right = tail
	tail.Left = head
	return Queue{Head: head, Tail: tail}
}

// ---------- Core Logic ----------

// Check = Get / Put
func (c *Cache) Check(word string) {
	// If exists → move to front
	if node, ok := c.Hash[word]; ok {
		c.remove(node)
		c.addToFront(node)
		fmt.Println("Cache hit:", word)
		return
	}

	// If not exists → insert
	fmt.Println("Cache miss:", word)

	// If capacity full → remove LRU
	if c.Queue.Length == c.Capacity {
		lru := c.Queue.Tail.Left
		c.remove(lru)
		delete(c.Hash, lru.Val)
	}

	// Add new node
	node := &Node{Val: word}
	c.addToFront(node)
	c.Hash[word] = node
}

// ---------- Queue Operations ----------

func (c *Cache) addToFront(node *Node) {
	first := c.Queue.Head.Right

	node.Right = first
	node.Left = c.Queue.Head

	first.Left = node
	c.Queue.Head.Right = node

	c.Queue.Length++
}

func (c *Cache) remove(node *Node) {
	prev := node.Left
	next := node.Right

	prev.Right = next
	next.Left = prev

	c.Queue.Length--
}

// ---------- Display ----------

func (c *Cache) Display() {
	fmt.Print("Cache state: ")
	curr := c.Queue.Head.Right
	for curr != c.Queue.Tail {
		fmt.Print(curr.Val, " <-")
		curr = curr.Right
	}
	fmt.Println()
}

// ---------- Main ----------

func main() {
	fmt.Println("Start cache")
	cache := NewCache()

	for _, word := range []string{
		"parrot", "avacado", "draganfruit",
		"tree", "patato", "tomato", "tree",
	} {
		cache.Check(word)
		cache.Display()
	}
}
