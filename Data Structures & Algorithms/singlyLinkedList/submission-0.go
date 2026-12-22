type Node struct {
	value int
	next  *Node
	prev  *Node
}

type LinkedList struct {
	head *Node
	tail *Node
}

func NewLinkedList() *LinkedList {
	return &LinkedList{}
}

func (ll *LinkedList) Get(index int) int {
	curr := ll.head
	idx := 0
	for curr != nil {
		if idx == index {
			return curr.value
		}
		idx++
		curr = curr.next
	}
	return -1
}

func (ll *LinkedList) InsertHead(val int) {
	newNode := &Node{value: val, next: ll.head}
	if ll.head != nil {
		ll.head.prev = newNode
	} else {
		ll.tail = newNode
	}
	ll.head = newNode
}

func (ll *LinkedList) InsertTail(val int) {
	newNode := &Node{value: val, prev: ll.tail}
	if ll.tail != nil {
		ll.tail.next = newNode
	} else {
		ll.head = newNode
	}
	ll.tail = newNode
}

func (ll *LinkedList) Remove(index int) bool {
	curr := ll.head
	idx := 0
	for curr != nil {
		if idx == index {
			if curr.prev != nil {
				curr.prev.next = curr.next
			} else {
				ll.head = curr.next
			}
			if curr.next != nil {
				curr.next.prev = curr.prev
			} else {
				ll.tail = curr.prev
			}
			return true
		}
		idx++
		curr = curr.next
	}
	return false
}

func (ll *LinkedList) GetValues() []int {
	res := []int{}
	curr := ll.head
	for curr != nil {
		res = append(res, curr.value)
		curr = curr.next
	}
	return res
}