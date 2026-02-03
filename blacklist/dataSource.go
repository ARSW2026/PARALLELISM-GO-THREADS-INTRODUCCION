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
	return ds.IsBlackListedConcurrentN(ip, len(ds.servers))
}

func (ds *DataSource) IsBlackListedConcurrentN(ip string, workers int) bool {
	if workers <= 0 {
		workers = 1
	}
	if workers > len(ds.servers) {
		workers = len(ds.servers)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results := make(chan bool, workers)
	work := make(chan *BlackList, len(ds.servers))
	var wg sync.WaitGroup

	for _, s := range ds.servers {
		work <- s
	}
	close(work)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for bl := range work {
				if bl.IsInBlackList(ip) {
					select {
					case results <- true:
					case <-ctx.Done():
					}
					return
				}
				select {
				case <-ctx.Done():
					return
				default:
				}
			}
		}()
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
