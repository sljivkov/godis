package main

import (
	"fmt"
)


func main() {
	store := NewStore()
	store.Set("ace", "spade")
	store.Set("king", "hearts")
	store.Delete("ace")
	store.Delete("two")
	fmt.Println(store.Get("ace"))
	fmt.Println(store.Get("queen"))
}
