/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {
    seenMap:=make(map[*ListNode]struct{})
	h:=head
	for h!=nil{
		
		if _,exists:=seenMap[h];exists{
			return true
		}else{
			seenMap[h]=struct{}{}
		}
		h=h.Next
	}
	return false
}
