/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
	if head==nil{
		return head
	}
    var revHead *ListNode
	curr:=head
	
	for curr!=nil{
		next:=curr.Next
		curr.Next=revHead
		revHead=curr
		curr=next
	}
	return revHead
}
