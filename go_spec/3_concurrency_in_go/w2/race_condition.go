package main

import (
	"fmt"
	"sync"
)

/*
RACE CONDITION EXPLAINED

Both goroutines below do `counter++` on the same shared variable with no
synchronization. That is a data race.

Why it breaks: `counter++` looks like one operation but is three:
  1. LOAD   read counter from memory into a register
  2. ADD    increment the register
  3. STORE  write the register back to memory
Nothing makes these three steps atomic. [Certain]

Example interleaving (counter starts at 5):

  Goroutine A            Goroutine B
  -----------            -----------
  LOAD  (reads 5)
                         LOAD  (reads 5)
  ADD   (reg = 6)
                         ADD   (reg = 6)
  STORE (counter = 6)
                         STORE (counter = 6)

Two increments ran, but counter only went from 5 to 6. One update was lost.
Repeated 100000 times per goroutine, the final value is expected to be
200000 but is usually lower, and differs from run to run. [Certain]

Why it is nondeterministic: the Go scheduler and the CPU cores decide the
interleaving, not your code. Different runs, machines, and GOMAXPROCS
values produce different results. With very small loops the bug may never
show up in practice, which is what makes it dangerous. [Certain]

Even if the compiler emits a single increment instruction on the target
architecture, it is not atomic across cores without a LOCK prefix. Also,
under the Go memory model a racy program has no guaranteed behavior, so the
"lost update" is the benign symptom, not the only possible one. [Likely]

Detect it:  go run -race race_condition.go
Fix it with one of:
  - sync.Mutex around the increment
  - sync/atomic (atomic.AddInt64) for a plain counter
  - a channel that serializes access to the value
*/

var counter int

func incrementA(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 100000; i++ {
		counter++ // unsynchronized read-modify-write
	}
}

func incrementB(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 100000; i++ {
		counter++ // races with incrementA
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	go incrementA(&wg)
	go incrementB(&wg)

	wg.Wait()

	fmt.Printf("expected 200000, got %d\n", counter)
}
