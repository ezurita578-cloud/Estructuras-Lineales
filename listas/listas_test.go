package main

import "testing"

func TestTaskListAdd(t *testing.T) {
	l := TaskList{}
	l.Add("tarea1")
	l.Add("tarea2")
	if l.Count() != 2 {
		t.Errorf("esperaba 2, obtuve %d", l.Count())
	}
}

func TestTaskListComplete(t *testing.T) {
	l := TaskList{}
	l.Add("tarea1")
	l.Complete("tarea1")
	temp := l.head
	if !temp.value.Done {
		t.Error("la tarea debe estar marcada como completada")
	}
}

func TestTaskListRemove(t *testing.T) {
	l := TaskList{}
	l.Add("tarea1")
	l.Add("tarea2")
	l.Remove("tarea1")
	if l.Count() != 1 {
		t.Errorf("esperaba 1, obtuve %d", l.Count())
	}
}

func TestDobleListAddFront(t *testing.T) {
	l := DobleList{}
	l.AddBack("b")
	l.AddFront("a")
	if l.head.value != "a" {
		t.Errorf("esperaba a al frente, obtuve %s", l.head.value)
	}
}

func TestDobleListRemoveFront(t *testing.T) {
	l := DobleList{}
	l.AddBack("a")
	l.AddBack("b")
	val := l.RemoveFront()
	if val != "a" {
		t.Errorf("esperaba a, obtuve %s", val)
	}
}

func TestDobleListRemoveBack(t *testing.T) {
	l := DobleList{}
	l.AddBack("a")
	l.AddBack("b")
	val := l.RemoveBack()
	if val != "b" {
		t.Errorf("esperaba b, obtuve %s", val)
	}
}

func TestCircularListAdd(t *testing.T) {
	l := CircularList{}
	l.Add("a")
	l.Add("b")
	l.Add("c")
	if l.size != 3 {
		t.Errorf("esperaba 3, obtuve %d", l.size)
	}
}

func TestCircularListRemove(t *testing.T) {
	l := CircularList{}
	l.Add("a")
	l.Add("b")
	val := l.Remove()
	if val != "a" {
		t.Errorf("esperaba a, obtuve %s", val)
	}
	if l.size != 1 {
		t.Errorf("esperaba 1, obtuve %d", l.size)
	}
}

// --- Benchmarks comparativos ---

func BenchmarkTaskListAdd(b *testing.B) {
	l := TaskList{}
	for i := 0; i < b.N; i++ {
		l.Add("tarea")
	}
}

func BenchmarkDobleListAddBack(b *testing.B) {
	l := DobleList{}
	for i := 0; i < b.N; i++ {
		l.AddBack("valor")
	}
}

func BenchmarkCircularListAdd(b *testing.B) {
	l := CircularList{}
	for i := 0; i < b.N; i++ {
		l.Add("valor")
	}
}

func BenchmarkTaskListRemove(b *testing.B) {
	l := TaskList{}
	for i := 0; i < b.N; i++ {
		l.Add("tarea")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Remove("tarea")
	}
}
