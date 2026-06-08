package kit_test

import (
	"sync"
	"testing"

	"minimall-lab/internal/kit"
)

func TestAtomicConfig_StoreLoad(t *testing.T) {
	var ac kit.AtomicConfig[struct{ N int }]
	ac.Store(struct{ N int }{N: 1})
	if ac.Load().N != 1 {
		t.Fatalf("got %d", ac.Load().N)
	}
	ac.Store(struct{ N int }{N: 2})
	if ac.Load().N != 2 {
		t.Fatalf("got %d", ac.Load().N)
	}
}

func TestAtomicConfig_ConcurrentReadWrite(t *testing.T) {
	ac := kit.NewAtomicConfig(0)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				ac.Store(n*1000 + j)
				_ = ac.Load()
			}
		}(i)
	}
	wg.Wait()
}
