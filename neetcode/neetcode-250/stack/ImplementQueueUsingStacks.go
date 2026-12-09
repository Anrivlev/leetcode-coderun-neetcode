//go:build ignore

package main

import (
	"container/list"
)

type MyQueue struct {
	stackIn  list.List
	stackOut list.List
}

func Constructor() MyQueue {
	return MyQueue{}
}

func (this *MyQueue) Push(x int) {
	this.stackIn.PushBack(x)
}

func (this *MyQueue) Pop() int {
	this.moveFromInToOut()
	back := this.stackOut.Back()
	this.stackOut.Remove(back)
	return back.Value.(int)
}

func (this *MyQueue) moveFromInToOut() {
	if this.stackOut.Len() == 0 {
		for elem := this.stackIn.Back(); elem != nil; elem = this.stackIn.Back() {
			this.stackIn.Remove(elem)
			this.stackOut.PushBack(elem.Value)
		}
	}
}

func (this *MyQueue) Peek() int {
	this.moveFromInToOut()
	back := this.stackOut.Back()
	return back.Value.(int)
}

func (this *MyQueue) Empty() bool {
	return this.stackIn.Len() == 0 && this.stackOut.Len() == 0
}

/**
 * Your MyQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Peek();
 * param4 := obj.Empty();
 */
