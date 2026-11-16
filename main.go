package main

import (
	"fmt"
)

func main() {
	store := NewStore(5)
	err := store.Set("ace", "spade")
	if err != nil {
		fmt.Println(err)
	}
	err = store.Set("king", "hearts")
	if err != nil {
		fmt.Println(err)
	}
	store.Delete("ace")
	store.Delete("two")

	val, err := store.Get("a")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(val)
}
