func hasDuplicate(nums []int) bool {
    numsMap:=make(map[int] struct{})
	for _,n := range nums{
		if _,exists:=numsMap[n]; exists{
			return true
		}
		numsMap[n]=struct{}{}
	}
	return false

}
