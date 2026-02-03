package blacklist

import (
	"context"
	"math/rand"
	"sync"
	"time"
)

type DataSource struct {
	servers []*BlackList
}

func randSource(seed int) *rand.Rand {
	return rand.New(rand.NewSource(time.Now().UnixNano() + int64(seed)))
}

func NewDataSource(numServers int, ipsPerServer int) *DataSource {
	servers := make([]*BlackList, numServers)

	for i := 0; i < numServers; i++ {
		rng := randSource(i)
		ips := GenerateIPs(rng, ipsPerServer)
		servers[i] = NewBlackList(ips)
	}

	return &DataSource{servers: servers}
}

func (ds *DataSource) IsBlackListed(ip string) bool {
	for _, s := range ds.servers {
		if s.IsInBlackList(ip) {
			return true
		}
	}
	return false
}

func (ds *DataSource) IsBlackListedConcurrent(ip string) bool {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results := make(chan bool, len(ds.servers))
	var wg sync.WaitGroup

	for _, s := range ds.servers {
		wg.Add(1)
		go func(bl *BlackList) {
			defer wg.Done()
			if bl.IsInBlackList(ip) {
				select {
				case results <- true:
				case <-ctx.Done():
				}
			}
		}(s)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for found := range results {
		if found {
			cancel()
			return true
		}
	}
	return false
}
