package main

import "fmt"

// --- Interfaz ---

type StackInterface interface {
	Push(value interface{})
	Pop() (interface{}, error)
	Peek() (interface{}, error)
	IsEmpty() bool
	Size() int
}

// --- Pila con slice (ArrayStack) ---

type Stack struct {
	items []string
}

func (s *Stack) Push(url string) {
	s.items = append(s.items, url)
}

func (s *Stack) Pop() string {
	if len(s.items) == 0 {
		return ""
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last
}

func (s *Stack) Peek() string {
	if len(s.items) == 0 {
		return ""
	}
	return s.items[len(s.items)-1]
}

func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack) Size() int {
	return len(s.items)
}

// --- Pila con lista enlazada (ListStack) ---

type NodeStack struct {
	value string
	next  *NodeStack
}

type ListStack struct {
	top  *NodeStack
	size int
}

func (s *ListStack) Push(value string) {
	nuevo := &NodeStack{value: value, next: s.top}
	s.top = nuevo
	s.size++
}

func (s *ListStack) Pop() string {
	if s.top == nil {
		return ""
	}
	val := s.top.value
	s.top = s.top.next
	s.size--
	return val
}

func (s *ListStack) Peek() string {
	if s.top == nil {
		return ""
	}
	return s.top.value
}

func (s *ListStack) IsEmpty() bool {
	return s.size == 0
}

func (s *ListStack) Size() int {
	return s.size
}

// --- Ejemplo: navegador con historial ---

type Browser struct {
	current string
	history Stack
	forward Stack
}

func (b *Browser) Visit(url string) {
	if b.current != "" {
		if len(b.history.items) >= 10 {
			b.history.items = b.history.items[1:]
		}
		b.history.Push(b.current)
	}
	b.current = url
	b.forward.items = []string{}
}

func (b *Browser) Back() {
	prev := b.history.Pop()
	if prev != "" {
		b.forward.Push(b.current)
		b.current = prev
	}
}

func (b *Browser) Forward() {
	next := b.forward.Pop()
	if next != "" {
		b.history.Push(b.current)
		b.current = next
	}
}

func main() {
	fmt.Println("=== Pila con slice ===")
	s := Stack{}
	s.Push("pagina1")
	s.Push("pagina2")
	s.Push("pagina3")
	fmt.Println("Tope:", s.Peek())
	fmt.Println("Sacando:", s.Pop())
	fmt.Println("Sacando:", s.Pop())
	fmt.Println("Tamano:", s.Size())

	fmt.Println("\n=== Pila con lista enlazada ===")
	ls := ListStack{}
	ls.Push("a")
	ls.Push("b")
	ls.Push("c")
	fmt.Println("Tope:", ls.Peek())
	fmt.Println("Sacando:", ls.Pop())
	fmt.Println("Tamano:", ls.Size())

	fmt.Println("\n=== Navegador con historial ===")
	b := Browser{}
	b.Visit("google.com")
	b.Visit("github.com")
	b.Visit("stackoverflow.com")
	fmt.Println("Actual:", b.current)
	b.Back()
	fmt.Println("Despues de back:", b.current)
	b.Forward()
	fmt.Println("Despues de forward:", b.current)
}
