package main

import "fmt"

// --- Interfaz ---

type ListInterface interface {
	InsertAt(index int, value interface{}) error
	RemoveAt(index int) (interface{}, error)
	GetAt(index int) (interface{}, error)
	Size() int
}

// --- Lista simple (SinglyLinkedList) ---

type Task struct {
	Title string
	Done  bool
}

type Node struct {
	value Task
	next  *Node
}

type TaskList struct {
	head *Node
}

func (l *TaskList) Add(title string) {
	newNode := &Node{value: Task{Title: title}}
	if l.head == nil {
		l.head = newNode
		return
	}
	temp := l.head
	for temp.next != nil {
		temp = temp.next
	}
	temp.next = newNode
}

func (l *TaskList) Complete(title string) {
	temp := l.head
	for temp != nil {
		if temp.value.Title == title {
			temp.value.Done = true
			return
		}
		temp = temp.next
	}
}

func (l *TaskList) Remove(title string) {
	if l.head == nil {
		return
	}
	if l.head.value.Title == title {
		l.head = l.head.next
		return
	}
	temp := l.head
	for temp.next != nil {
		if temp.next.value.Title == title {
			temp.next = temp.next.next
			return
		}
		temp = temp.next
	}
}

func (l *TaskList) Count() int {
	count := 0
	temp := l.head
	for temp != nil {
		count++
		temp = temp.next
	}
	return count
}

func (l *TaskList) Print() {
	temp := l.head
	for temp != nil {
		fmt.Println("-", temp.value.Title, "| Done:", temp.value.Done)
		temp = temp.next
	}
}

// --- Lista doble (DoublyLinkedList) ---

type NodeDoble struct {
	value    string
	next     *NodeDoble
	anterior *NodeDoble
}

type DobleList struct {
	head *NodeDoble
	tail *NodeDoble
}

func (l *DobleList) AddFront(value string) {
	nuevo := &NodeDoble{value: value}
	if l.head == nil {
		l.head = nuevo
		l.tail = nuevo
		return
	}
	nuevo.next = l.head
	l.head.anterior = nuevo
	l.head = nuevo
}

func (l *DobleList) AddBack(value string) {
	nuevo := &NodeDoble{value: value}
	if l.tail == nil {
		l.head = nuevo
		l.tail = nuevo
		return
	}
	nuevo.anterior = l.tail
	l.tail.next = nuevo
	l.tail = nuevo
}

func (l *DobleList) RemoveFront() string {
	if l.head == nil {
		return ""
	}
	val := l.head.value
	l.head = l.head.next
	if l.head != nil {
		l.head.anterior = nil
	}
	return val
}

func (l *DobleList) RemoveBack() string {
	if l.tail == nil {
		return ""
	}
	val := l.tail.value
	l.tail = l.tail.anterior
	if l.tail != nil {
		l.tail.next = nil
	}
	return val
}

func (l *DobleList) PrintForward() {
	temp := l.head
	for temp != nil {
		fmt.Print(temp.value, " -> ")
		temp = temp.next
	}
	fmt.Println("nil")
}

func (l *DobleList) PrintBackward() {
	temp := l.tail
	for temp != nil {
		fmt.Print(temp.value, " -> ")
		temp = temp.anterior
	}
	fmt.Println("nil")
}

// --- Lista circular (CircularLinkedList) ---

type NodeCircular struct {
	value string
	next  *NodeCircular
}

type CircularList struct {
	tail *NodeCircular
	size int
}

func (l *CircularList) Add(value string) {
	nuevo := &NodeCircular{value: value}
	if l.tail == nil {
		nuevo.next = nuevo
		l.tail = nuevo
		l.size++
		return
	}
	nuevo.next = l.tail.next
	l.tail.next = nuevo
	l.tail = nuevo
	l.size++
}

func (l *CircularList) Remove() string {
	if l.tail == nil {
		return ""
	}
	head := l.tail.next
	val := head.value
	if l.size == 1 {
		l.tail = nil
		l.size--
		return val
	}
	l.tail.next = head.next
	l.size--
	return val
}

func (l *CircularList) Print(vueltas int) {
	if l.tail == nil {
		return
	}
	actual := l.tail.next
	for i := 0; i < vueltas; i++ {
		fmt.Print(actual.value, " -> ")
		actual = actual.next
	}
	fmt.Println("...")
}

func main() {
	fmt.Println("=== Lista simple (tareas) ===")
	list := TaskList{}
	list.Add("Aprender Go")
	list.Add("Hacer tarea")
	list.Add("Estudiar estructuras")
	list.Complete("Aprender Go")
	list.Remove("Hacer tarea")
	fmt.Println("Tareas:", list.Count())
	list.Print()

	fmt.Println("\n=== Lista doble ===")
	dl := DobleList{}
	dl.AddBack("lunes")
	dl.AddBack("martes")
	dl.AddBack("miercoles")
	dl.AddFront("domingo")
	fmt.Print("Hacia adelante: ")
	dl.PrintForward()
	fmt.Print("Hacia atras: ")
	dl.PrintBackward()
	fmt.Println("Quitando frente:", dl.RemoveFront())
	fmt.Println("Quitando final:", dl.RemoveBack())

	fmt.Println("\n=== Lista circular (playlist) ===")
	cl := CircularList{}
	cl.Add("Cancion 1")
	cl.Add("Cancion 2")
	cl.Add("Cancion 3")
	fmt.Print("Reproduciendo: ")
	cl.Print(6)
}
