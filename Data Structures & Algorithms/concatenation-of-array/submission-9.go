func getConcatenation(nums []int) []int {
    ans:=make([]int,0,len(nums))
	for i:=0;i<2;i++{
		ans=append(ans, nums...)
	}
	return  ans
}
