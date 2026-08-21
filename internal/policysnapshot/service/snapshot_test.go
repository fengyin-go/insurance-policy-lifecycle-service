package service_test

import (
	"insurance/internal/policysnapshot/cache"
	"insurance/internal/policysnapshot/service"
	"insurance/internal/policysnapshot/store"
	"insurance/internal/policysnapshot/worker"
	"runtime"
	"sync"
	"testing"
)

func TestPublishedPolicySnapshotIsolation(t *testing.T) {
	r := store.New(map[string]string{"policy_state": "pending"})
	p := service.New(r, &cache.Cache{})
	u := worker.New(r)
	published := p.Publish()
	u.Apply("policy_state", "active")
	if published["policy_state"] != "pending" {
		t.Errorf("published policy snapshot changed to %q", published["policy_state"])
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 2000; i++ {
			service.Checksum(published)
			runtime.Gosched()
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 2000; i++ {
			u.Apply("paid_cents", string(rune(i)))
			runtime.Gosched()
		}
	}()
	close(start)
	wg.Wait()
}
