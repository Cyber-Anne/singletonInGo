package main

import (
	"fmt"
	"sync"
)

// LazyInitialization 
type LazyInitialization struct{}

var (
	lazyInstance  *LazyInitialization
	lazyOnce     sync.Once
)

func GetLazyInstance() *LazyInitialization {
	lazyOnce.Do(func() {
		lazyInstance = &LazyInitialization{}
		fmt.Println("New object created!")
	})
	
	if lazyInstance != nil {
		fmt.Println("Existing object returned!")
	}
	
	return lazyInstance
}

// EagerInitialization 
type EagerInitialization struct{}

var eagerInstance *EagerInitialization

func init() {
	eagerInstance = &EagerInitialization{}
	fmt.Println("Object created as soon as program started running!")
}

func GetEagerInstance() *EagerInitialization {
	fmt.Println("Existing object returned!")
	return eagerInstance
}

func main() {
	
	// fmt.Println("=== Lazy Initialization ===")
	// obj1 := GetLazyInstance()
	// obj2 := GetLazyInstance()
	// fmt.Println("Are both references the same object?", obj1 == obj2)
	// fmt.Println()

	// EagerInitialization
	fmt.Println("=== Eager Initialization ===")
	obj1 := GetEagerInstance()
	obj2 := GetEagerInstance()
	fmt.Println("Are both references the same object?", obj1 == obj2)
}