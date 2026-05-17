package main

import "testing"

func TestStackPush(t *testing.T) {
	s := Stack{}
	s.Push("a")
	s.Push("b")
	if s.Size() != 2 {
		t.Errorf("esperaba 2, obtuve %d", s.Size())
	}
}

func TestStackPop(t *testing.T) {
	s := Stack{}
	s.Push("a")
	s.Push("b")
	val := s.Pop()
	if val != "b" {
		t.Errorf("esperaba b, obtuve %s", val)
	}
}

func TestStackPopVacia(t *testing.T) {
	s := Stack{}
	val := s.Pop()
	if val != "" {
		t.Errorf("esperaba vacio, obtuve %s", val)
	}
}

func TestStackPeek(t *testing.T) {
	s := Stack{}
	s.Push("x")
	val := s.Peek()
	if val != "x" {
		t.Errorf("esperaba x, obtuve %s", val)
	}
	if s.Size() != 1 {
		t.Error("peek no debe quitar elementos")
	}
}

func TestStackIsEmpty(t *testing.T) {
	s := Stack{}
	if !s.IsEmpty() {
		t.Error("debe estar vacia al inicio")
	}
	s.Push("a")
	if s.IsEmpty() {
		t.Error("no debe estar vacia")
	}
}

func TestListStackPush(t *testing.T) {
	s := ListStack{}
	s.Push("a")
	s.Push("b")
	if s.Size() != 2 {
		t.Errorf("esperaba 2, obtuve %d", s.Size())
	}
}

func TestListStackPop(t *testing.T) {
	s := ListStack{}
	s.Push("a")
	s.Push("b")
	val := s.Pop()
	if val != "b" {
		t.Errorf("esperaba b, obtuve %s", val)
	}
}

func TestListStackPopVacia(t *testing.T) {
	s := ListStack{}
	val := s.Pop()
	if val != "" {
		t.Errorf("esperaba vacio, obtuve %s", val)
	}
}

// --- Benchmarks comparativos ---

func BenchmarkStackPush(b *testing.B) {
	s := Stack{}
	for i := 0; i < b.N; i++ {
		s.Push("valor")
	}
}

func BenchmarkListStackPush(b *testing.B) {
	s := ListStack{}
	for i := 0; i < b.N; i++ {
		s.Push("valor")
	}
}

func BenchmarkStackPop(b *testing.B) {
	s := Stack{}
	for i := 0; i < b.N; i++ {
		s.Push("valor")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Pop()
	}
}

func BenchmarkListStackPop(b *testing.B) {
	s := ListStack{}
	for i := 0; i < b.N; i++ {
		s.Push("valor")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Pop()
	}
}
