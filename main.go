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
	ipsPerServer := 9_000_000

	fmt.Println("Creando DataSource...")
	start := time.Now()
	ds := blacklist.NewDataSource(numServers, ipsPerServer)
	fmt.Println("Creado en:", time.Since(start))

	testIP := "8.8.8.8"

	repetitions := 50_000

	// ================= SECUENCIAL =================
	fmt.Println("\n=== SECUENCIAL ===")
	start = time.Now()
	for i := 0; i < repetitions; i++ {
		ds.IsBlackListed(testIP)
	}
	elapsedSeq := time.Since(start)

	// ================= CONCURRENTE =================
	fmt.Println("\n=== CONCURRENTE ===")
	start = time.Now()
	for i := 0; i < repetitions; i++ {
		ds.IsBlackListedConcurrent(testIP)
	}
	elapsedCon := time.Since(start)

	// ================= RESULTADOS =================
	fmt.Println("\n=== RESULTADOS ===")
	fmt.Println("Repeticiones:", repetitions)

	fmt.Println("Secuencial total:  ", elapsedSeq)
	fmt.Println("Secuencial promedio:",
		elapsedSeq.Microseconds()/int64(repetitions), "µs")

	fmt.Println("Concurrente total:", elapsedCon)
	fmt.Println("Concurrente promedio:",
		elapsedCon.Microseconds()/int64(repetitions), "µs")
}
