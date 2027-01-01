func missingNumber(nums []int) int {
	slices.Sort(nums)
	for i, val:=range nums{
		if i!=val{
			return i 
		}
	}
	return len(nums)
}
