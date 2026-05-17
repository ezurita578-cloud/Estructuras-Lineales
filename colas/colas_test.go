package main

import (
	"sync"
	"testing"
)

func TestQueueEnqueue(t *testing.T) {
	q := Queue{}
	q.Enqueue(Client{"Ana", false})
	q.Enqueue(Client{"Luis", false})
	if q.Size() != 2 {
		t.Errorf("esperaba 2, obtuve %d", q.Size())
	}
}

func TestQueueVIP(t *testing.T) {
	q := Queue{}
	q.Enqueue(Client{"Ana", false})
	q.Enqueue(Client{"Pedro", true})
	first := q.Peek()
	if first.Name != "Pedro" {
		t.Errorf("el VIP debe ser primero, obtuve %s", first.Name)
	}
}

func TestQueueDequeue(t *testing.T) {
	q := Queue{}
	q.Enqueue(Client{"Ana", false})
	q.Enqueue(Client{"Luis", false})
	val := q.Dequeue()
	if val.Name != "Ana" {
		t.Errorf("esperaba Ana, obtuve %s", val.Name)
	}
}

func TestQueueIsEmpty(t *testing.T) {
	q := Queue{}
	if !q.IsEmpty() {
		t.Error("debe estar vacia al inicio")
	}
	q.Enqueue(Client{"Ana", false})
	if q.IsEmpty() {
		t.Error("no debe estar vacia")
	}
}

func TestCircularQueueLlena(t *testing.T) {
	q := NewCircularQueue(2)
	q.Enqueue("a")
	q.Enqueue("b")
	ok := q.Enqueue("c")
	if ok {
		t.Error("debe retornar false cuando esta llena")
	}
}

func TestCircularQueueOrden(t *testing.T) {
	q := NewCircularQueue(3)
	q.Enqueue("a")
	q.Enqueue("b")
	val := q.Dequeue()
	if val != "a" {
		t.Errorf("esperaba a, obtuve %s", val)
	}
}

func TestPriorityQueueOrden(t *testing.T) {
	q := PriorityQueue{}
	q.Enqueue(Job{"normal", 5})
	q.Enqueue(Job{"urgente", 1})
	first := q.Dequeue()
	if first.Name != "urgente" {
		t.Errorf("esperaba urgente, obtuve %s", first.Name)
	}
}

func TestConcurrentQueueGoroutines(t *testing.T) {
	q := ConcurrentQueue{}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q.Enqueue("dato")
		}()
	}
	wg.Wait()
	if q.Size() != 10 {
		t.Errorf("esperaba 10, obtuve %d", q.Size())
	}
}

// --- Benchmarks comparativos ---

func BenchmarkQueueEnqueue(b *testing.B) {
	q := Queue{}
	for i := 0; i < b.N; i++ {
		q.Enqueue(Client{"Ana", false})
	}
}

func BenchmarkCircularQueueEnqueue(b *testing.B) {
	q := NewCircularQueue(b.N + 1)
	for i := 0; i < b.N; i++ {
		q.Enqueue("valor")
	}
}

func BenchmarkPriorityQueueEnqueue(b *testing.B) {
	q := PriorityQueue{}
	for i := 0; i < b.N; i++ {
		q.Enqueue(Job{"trabajo", b.N - i})
	}
}

func BenchmarkConcurrentQueueEnqueue(b *testing.B) {
	q := ConcurrentQueue{}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			q.Enqueue("valor")
		}
	})
}
