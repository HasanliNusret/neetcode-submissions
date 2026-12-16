func twoSum(nums []int, target int) []int {
   seen:=make(map[int]int)
   for i,v:=range nums{
		need:=target-v
		if j,ok:=seen[v];ok{
			return []int{j,i}
		}
		seen[need]=i

   }
   return  []int{}
}
