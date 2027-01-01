/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {
    seenMap:=make(map[*ListNode]struct{})
	for head!=nil{
		if _,exists:=seenMap[head];exists{
			return true
		}else{
			seenMap[head]=struct{}{}
		}
		head=head.Next
	}
	return false
}
