package concurrent

import (
	"fmt"
	"sync"
)

type CounterThread struct {
	start  int
	actual int
	end    int
}

func (ct CounterThread) Run(wg *sync.WaitGroup, start int, end int) {
	defer wg.Done()
	for i := start; i < end; i++ {
		ct.actual = i
		fmt.Println(ct.actual)
	}
}
