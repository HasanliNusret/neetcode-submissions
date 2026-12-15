func hasDuplicate(nums []int) bool {
    n:=len(nums)
	m:=make(map[int]struct{},n)
	for i:=0;i<n;i++{
		if _,ok:=m[nums[i]];ok{
			return  true
		}
		m[nums[i]]=struct{}{}
	}
	return false
}