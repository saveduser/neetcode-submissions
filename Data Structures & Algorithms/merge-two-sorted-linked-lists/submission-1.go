/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	newList :=&ListNode{}
	tail:=newList
    h1:=list1
	h2:=list2
	for h1!=nil && h2!=nil{
		if h1.Val<=h2.Val{
			tail.Next=h1
			h1=h1.Next
		}else{
			tail.Next=h2
			h2=h2.Next
		}
		tail=tail.Next
	}
	if h1!=nil{
		tail.Next=h1
	}
	if h2!=nil{
		tail.Next=h2
	}
	return newList.Next
	
}
