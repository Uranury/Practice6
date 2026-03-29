package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var safeMap sync.Map

	for i := 0; i < 100; i++ {
		go func(key int) {
			safeMap.Store("key", key)
		}(i)
	}

	time.Sleep(10 * time.Millisecond)

	value, ok := safeMap.Load("key")
	if ok {
		fmt.Printf("Value: %d\n", value.(int))
	}
}

/*
type SafeMap struct {
	mu sync.RWMutex
	m  map[string]int
}

func (s *SafeMap) Store(key string, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
}

func (s *SafeMap) Load(key string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[key]
	return v, ok
}

func main() {
	safeMap := &SafeMap{m: make(map[string]int)}

	for i := 0; i < 100; i++ {
		go func(key int) {
			safeMap.Store("key", key)
		}(i)
	}

	time.Sleep(10 * time.Millisecond)

	value, ok := safeMap.Load("key")
	if ok {
		fmt.Printf("Value: %d\n", value)
	}
}

*/

/*
func main() {
	unsafeMap := make(map[string]int)
	for i := 0; i < 100; i++ {
		go func(key int) {
			unsafeMap["key"] = key
		}(i)
	}
	value := unsafeMap["key"]
	fmt.Printf("Value: %d\n", value)
}
*/
