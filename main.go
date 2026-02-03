package main

import (
	"fmt"
	"main/blacklist"
	"main/concurrent"
	"sync"
	"time"
)

func mainThread() {
	var wg sync.WaitGroup
	wg.Add(3)
	counter := [4]int{0, 100, 200, 300}
	j := 1
	for i := 0; i < 3; i++ {
		ct := concurrent.CounterThread{}
		go ct.Run(&wg, counter[i], counter[j])
		j++
	}
	wg.Wait()
}

func main() {
	numServers := 10
	ipsPerServer := 100_000

	fmt.Println("Creando DataSource...")
	start := time.Now()
	ds := blacklist.NewDataSource(numServers, ipsPerServer)
	fmt.Println("Creado en:", time.Since(start))

	testIP := "8.8.8.8"

	repetitions := 1000
	workers := []int{200, 500}

	// ================= SECUENCIAL =================
	fmt.Println("\n=== SECUENCIAL ===")
	start = time.Now()
	for i := 0; i < repetitions; i++ {
		ds.IsBlackListed(testIP)
	}
	elapsedSeq := time.Since(start)

	// ================= CONCURRENTE =================
	fmt.Println("\n=== CONCURRENTE ===")
	for _, w := range workers {
		start = time.Now()
		for i := 0; i < repetitions; i++ {
			ds.IsBlackListedConcurrentN(testIP, w)
		}
		elapsedCon := time.Since(start)
		fmt.Printf("Workers %d -> total %v, avg %d µs\n",
			w, elapsedCon, elapsedCon.Microseconds()/int64(repetitions))
	}

	// ================= RESULTADOS =================
	fmt.Println("\n=== RESULTADOS ===")
	fmt.Println("Repeticiones:", repetitions)

	fmt.Println("Secuencial total:  ", elapsedSeq)
	fmt.Println("Secuencial promedio:",
		elapsedSeq.Microseconds()/int64(repetitions), "µs")
}
