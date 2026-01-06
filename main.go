package main

import (
	// "container/list"
	"fmt"
)

type Node struct{
	data int
	next *Node
}

type LinkedList struct{
	head *Node
	tail *Node
}

func (list *LinkedList) insertAtHead(val int){
	newNode:=&Node{
		data: val,
		next: list.head,
	}
	list.head=newNode
	if list.tail == nil {
		list.tail = newNode
	}
}

func (list *LinkedList) insertAtTail(val int){
	newNode:=&Node{data: val}

	if list.head==nil{
		list.head=newNode
		list.tail=newNode
		return
	}

	// current:=list.head
	// for current.next!=nil{
	// 	current=current.next
	// }
	// current.next=newNode
	list.head.next=newNode
	list.tail=newNode

}

func (list *LinkedList) Search(val int)bool{
	current:=list.head
	for current !=nil{
		if current.data==val{
			return  true
		}
		current=current.next
	}
	return false
}

func (list *LinkedList) Delete(val int){
	if list.head==nil{
		return
	}

	if list.head.data==val{
		list.head=list.head.next
		if list.head == nil {
			list.tail = nil
		}
		return
	}

	current:=list.head
	for current.next!=nil && current.next.data!=val{
		current=current.next
	}

	// if current.next!=nil{
	// 	current.next=current.next.next
	// }
	if current.next != nil {
		if current.next == list.tail {
			list.tail = current
		}
		current.next = current.next.next
	}
}

func (list *LinkedList) Print(){
	current:=list.head
	for current !=nil{
		fmt.Print(current.data,"->")
		current=current.next
	}
	fmt.Println("nil")
}


func main(){
	list:=LinkedList{}

	list.insertAtHead(10)
	list.insertAtHead(12)
	list.insertAtTail(30)
	list.insertAtTail(33)
	fmt.Println(list.Search(12))

	list.Print()

	list.Delete(30)
	list.Print()
}