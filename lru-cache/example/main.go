// Package main demonstrates basic operations of the LRU cache.
package main

import (
	"fmt"
	"log"

	lrucache "github.com/beingaloksharma/go-programs/lru-cache"
)

func main() {
	cache, err := lrucache.New(3)
	if err != nil {
		log.Fatal(err)
	}

	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Put("c", 3)
	fmt.Println("Initial keys (MRU -> LRU):", cache.Keys())

	// Access "a" to promote it to most recently used.
	if val, ok := cache.Get("a"); ok {
		fmt.Println("Get(\"a\"):", val)
	}
	fmt.Println("After Get(\"a\") (MRU -> LRU):", cache.Keys())

	// Adding "d" evicts the least recently used key ("b").
	cache.Put("d", 4)
	fmt.Println("After Put(\"d\", 4) (MRU -> LRU):", cache.Keys())

	if _, ok := cache.Get("b"); !ok {
		fmt.Println("Key \"b\" was evicted as expected")
	}
}
