package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	numPhilosophers = 5
	timesToEat      = 3
	maxEating       = 2
)

type Chopstick struct{ sync.Mutex }

type Philosopher struct {
	number          int // 1..5
	leftCS, rightCS *Chopstick
	requestCh       chan<- int      // ask host for permission (sends philosopher number)
	doneCh          chan<- int      // tell host we're finished eating
	grantCh         <-chan struct{} // host's permission arrives here
}

// host runs in its own goroutine. It stops accepting requests while
// maxEating philosophers are eating (receiving from a nil channel blocks forever).
func host(requestCh <-chan int, doneCh <-chan int, grants []chan struct{}, quit <-chan struct{}) {
	eating := 0
	for {
		var req <-chan int
		if eating < maxEating {
			req = requestCh
		}
		select {
		case id := <-req:
			eating++
			grants[id-1] <- struct{}{} // buffered (cap 1), never blocks the host
		case <-doneCh:
			eating--
		case <-quit:
			return
		}
	}
}

func (p *Philosopher) dine(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < timesToEat; i++ {
		// 1. Get permission from the host.
		p.requestCh <- p.number
		<-p.grantCh

		// 2. Pick up chopsticks in random order (not lowest-numbered first).
		first, second := p.leftCS, p.rightCS
		if rand.Intn(2) == 0 {
			first, second = second, first
		}
		first.Lock()
		second.Lock()

		fmt.Printf("starting to eat %d\n", p.number)
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
		fmt.Printf("finishing eating %d\n", p.number)

		// 3. Release chopsticks, then tell the host.
		second.Unlock()
		first.Unlock()
		p.doneCh <- p.number

		time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond) // think
	}
}

func main() {
	chopsticks := make([]*Chopstick, numPhilosophers)
	for i := range chopsticks {
		chopsticks[i] = new(Chopstick)
	}

	requestCh := make(chan int)
	doneCh := make(chan int)
	quit := make(chan struct{})

	grants := make([]chan struct{}, numPhilosophers)
	for i := range grants {
		grants[i] = make(chan struct{}, 1)
	}

	go host(requestCh, doneCh, grants, quit)

	var wg sync.WaitGroup
	for i := 0; i < numPhilosophers; i++ {
		p := &Philosopher{
			number:    i + 1,
			leftCS:    chopsticks[i],
			rightCS:   chopsticks[(i+1)%numPhilosophers],
			requestCh: requestCh,
			doneCh:    doneCh,
			grantCh:   grants[i],
		}
		wg.Add(1)
		go p.dine(&wg)
	}

	wg.Wait()
	close(quit)
}
