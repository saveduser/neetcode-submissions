func twoSum(nums []int, target int) []int {
    comp:=make(map[int]int)
	for i,val:=range nums{
		compli:=target-val
		if e,exists:=comp[compli];exists{ 
			return []int{e,i}
		}
		comp[val]= i 
		
	}
	return []int{}
}
