package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type SemaphoreLock struct {
	ch chan struct{}
}

func (s *SemaphoreLock) Lock()   { s.ch <- struct{}{} }
func (s *SemaphoreLock) Unlock() { <-s.ch }

type SpinLock struct {
	flag int32
}

func (s *SpinLock) Lock() {
	for !atomic.CompareAndSwapInt32(&s.flag, 0, 1) {
	}
}

func (s *SpinLock) Unlock() { atomic.StoreInt32(&s.flag, 0) }

type SpinWaitLock struct {
	flag int32
}

func (s *SpinWaitLock) Lock() {
	count := 0
	for !atomic.CompareAndSwapInt32(&s.flag, 0, 1) {
		count++
		if count > 10 {
			runtime.Gosched()
		}
	}
}

func (s *SpinWaitLock) Unlock() { atomic.StoreInt32(&s.flag, 0) }

type Monitor struct {
	m    sync.Mutex
	cond *sync.Cond
	busy bool
}

func NewMonitor() *Monitor {
	mon := &Monitor{}
	mon.cond = sync.NewCond(&mon.m)
	return mon
}

func (mon *Monitor) Lock() {
	mon.m.Lock()
	defer mon.m.Unlock()
	for mon.busy {
		mon.cond.Wait()
	}
	mon.busy = true
}

func (mon *Monitor) Unlock() {
	mon.m.Lock()
	defer mon.m.Unlock()
	mon.busy = false
	mon.cond.Signal()
}

type Barrier struct {
	m     sync.Mutex
	cond  *sync.Cond
	size  int
	count int
	phase int
}

func NewBarrier(size int) *Barrier {
	b := &Barrier{size: size}
	b.cond = sync.NewCond(&b.m)
	return b
}

func (b *Barrier) Wait() {
	b.m.Lock()
	defer b.m.Unlock()
	phase := b.phase
	b.count++
	if b.count == b.size {
		b.count = 0
		b.phase++
		b.cond.Broadcast()
		return
	}
	for phase == b.phase {
		b.cond.Wait()
	}
}

type Result struct {
	track []byte
	order []int
}

func randomChar(gen *rand.Rand) byte {
	return byte(33 + gen.Intn(94))
}

func raceWithLock(lock sync.Locker, threads, count int) Result {
	var res Result
	var wg sync.WaitGroup
	start := make(chan struct{})

	for id := 0; id < threads; id++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			gen := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
			<-start
			for i := 0; i < count; i++ {
				c := randomChar(gen)
				lock.Lock()
				res.track = append(res.track, c)
				lock.Unlock()
			}
			lock.Lock()
			res.order = append(res.order, id+1)
			lock.Unlock()
		}(id)
	}

	close(start)
	wg.Wait()
	return res
}

func raceWithBarrier(threads, count int) Result {
	res := Result{track: make([]byte, threads*count)}
	barrier := NewBarrier(threads)
	var m sync.Mutex
	var wg sync.WaitGroup

	for id := 0; id < threads; id++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			gen := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
			for i := 0; i < count; i++ {
				barrier.Wait()
				res.track[i*threads+id] = randomChar(gen)
			}
			m.Lock()
			res.order = append(res.order, id+1)
			m.Unlock()
		}(id)
	}

	wg.Wait()
	return res
}

type Primitive struct {
	name string
	run  func(int, int) Result
}

var primitives = []Primitive{
	{"Mutex", func(t, c int) Result { return raceWithLock(&sync.Mutex{}, t, c) }},
	{"Semaphore", func(t, c int) Result { return raceWithLock(&SemaphoreLock{make(chan struct{}, 1)}, t, c) }},
	{"Barrier", raceWithBarrier},
	{"SpinLock", func(t, c int) Result { return raceWithLock(&SpinLock{}, t, c) }},
	{"SpinWait", func(t, c int) Result { return raceWithLock(&SpinWaitLock{}, t, c) }},
	{"Monitor", func(t, c int) Result { return raceWithLock(NewMonitor(), t, c) }},
}

func main() {
	var threads, count int
	fmt.Print("Количество потоков: ")
	_, err1 := fmt.Scan(&threads)
	fmt.Print("Символов на поток: ")
	_, err2 := fmt.Scan(&count)

	if err1 != nil || err2 != nil || threads < 1 || threads > 1000 || count < 1 || count > 1000000 {
		fmt.Println("Ошибка ввода")
		return
	}

	for _, p := range primitives {
		begin := time.Now()
		res := p.run(threads, count)
		elapsed := time.Since(begin)

		fmt.Println()
		fmt.Println(p.name)
		fmt.Println("Трасса:", string(res.track[:min(60, len(res.track))]))
		fmt.Println("Порядок финиша:", res.order)
		fmt.Println("Всего символов:", len(res.track))
		fmt.Printf("Время: %.3f мс\n", float64(elapsed.Microseconds())/1000)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
