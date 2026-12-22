func twoSum(nums []int, target int) []int {
    comp:=make(map[int]int)
	for i,val:=range nums{
		compli:=target-val //6,5,4
		if e,exists:=comp[compli];exists{ // 6->0, 5->1,4->2
			return []int{e,i}
		}
		comp[val]= i //4->0,5->1,6->2
		
	}
	return []int{}
}
