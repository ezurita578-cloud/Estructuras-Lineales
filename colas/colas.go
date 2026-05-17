package main

import (
	"fmt"
	"sync"
)

// --- Interfaz ---

type QueueInterface interface {
	Enqueue(value interface{})
	Dequeue() (interface{}, error)
	Front() (interface{}, error)
	IsEmpty() bool
	Size() int
}

// --- Cola simple con prioridad VIP ---

type Client struct {
	Name  string
	IsVIP bool
}

type Queue struct {
	items []Client
}

func (q *Queue) Enqueue(c Client) {
	if c.IsVIP {
		q.items = append([]Client{c}, q.items...)
	} else {
		q.items = append(q.items, c)
	}
}

func (q *Queue) Dequeue() Client {
	if len(q.items) == 0 {
		return Client{}
	}
	first := q.items[0]
	q.items = q.items[1:]
	return first
}

func (q *Queue) Peek() Client {
	if len(q.items) == 0 {
		return Client{}
	}
	return q.items[0]
}

func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

func (q *Queue) Size() int {
	return len(q.items)
}

// --- Cola circular ---

type CircularQueue struct {
	items     []string
	frente    int
	final     int
	tam       int
	capacidad int
}

func NewCircularQueue(capacidad int) *CircularQueue {
	return &CircularQueue{
		items:     make([]string, capacidad),
		capacidad: capacidad,
	}
}

func (q *CircularQueue) Enqueue(val string) bool {
	if q.tam == q.capacidad {
		fmt.Println("Cola llena")
		return false
	}
	q.items[q.final] = val
	q.final = (q.final + 1) % q.capacidad
	q.tam++
	return true
}

func (q *CircularQueue) Dequeue() string {
	if q.tam == 0 {
		return ""
	}
	val := q.items[q.frente]
	q.frente = (q.frente + 1) % q.capacidad
	q.tam--
	return val
}

func (q *CircularQueue) IsEmpty() bool {
	return q.tam == 0
}

func (q *CircularQueue) Size() int {
	return q.tam
}

// --- Cola de prioridad ---

type Job struct {
	Name     string
	Priority int
}

type PriorityQueue struct {
	items []Job
}

func (q *PriorityQueue) Enqueue(j Job) {
	q.items = append(q.items, j)
	for i := len(q.items) - 1; i > 0; i-- {
		if q.items[i].Priority < q.items[i-1].Priority {
			q.items[i], q.items[i-1] = q.items[i-1], q.items[i]
		} else {
			break
		}
	}
}

func (q *PriorityQueue) Dequeue() Job {
	if len(q.items) == 0 {
		return Job{}
	}
	first := q.items[0]
	q.items = q.items[1:]
	return first
}

func (q *PriorityQueue) IsEmpty() bool {
	return len(q.items) == 0
}

func (q *PriorityQueue) Size() int {
	return len(q.items)
}

// --- Cola concurrente (thread-safe) ---

type ConcurrentQueue struct {
	items []string
	mu    sync.Mutex
}

func (q *ConcurrentQueue) Enqueue(val string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, val)
}

func (q *ConcurrentQueue) Dequeue() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return ""
	}
	val := q.items[0]
	q.items = q.items[1:]
	return val
}

func (q *ConcurrentQueue) Size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

// --- Ejemplo: banco ---

type Bank struct {
	line Queue
}

func (b *Bank) Arrive(name string, isVIP bool) {
	b.line.Enqueue(Client{Name: name, IsVIP: isVIP})
}

func (b *Bank) Attend() {
	client := b.line.Dequeue()
	if client.Name != "" {
		fmt.Println("Atendiendo a:", client.Name)
	} else {
		fmt.Println("No hay clientes")
	}
}

func (b *Bank) Next() {
	client := b.line.Peek()
	if client.Name != "" {
		fmt.Println("Siguiente en fila:", client.Name)
	} else {
		fmt.Println("No hay clientes en fila")
	}
}

func main() {
	fmt.Println("=== Cola simple (banco) ===")
	bank := Bank{}
	bank.Arrive("Ana", false)
	bank.Arrive("Luis", false)
	bank.Arrive("Pedro", true)
	bank.Next()
	bank.Attend()
	bank.Attend()
	bank.Attend()

	fmt.Println("\n=== Cola circular ===")
	cq := NewCircularQueue(3)
	cq.Enqueue("tarea1")
	cq.Enqueue("tarea2")
	cq.Enqueue("tarea3")
	cq.Enqueue("tarea4")
	fmt.Println("Sacando:", cq.Dequeue())
	cq.Enqueue("tarea4")
	fmt.Println("Tamano:", cq.Size())

	fmt.Println("\n=== Cola de prioridad ===")
	pq := PriorityQueue{}
	pq.Enqueue(Job{"trabajo normal", 5})
	pq.Enqueue(Job{"trabajo urgente", 1})
	pq.Enqueue(Job{"trabajo bajo", 10})
	for !pq.IsEmpty() {
		j := pq.Dequeue()
		fmt.Println("Procesando:", j.Name)
	}

	fmt.Println("\n=== Cola concurrente ===")
	cq2 := ConcurrentQueue{}
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			cq2.Enqueue(fmt.Sprintf("peticion %d", n))
		}(i)
	}
	wg.Wait()
	fmt.Println("Peticiones recibidas:", cq2.Size())
}
