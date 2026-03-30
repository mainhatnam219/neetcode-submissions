func threeSum(nums []int) [][]int {
	sort.Ints(nums)

	var result [][]int
	
	for i := 0; i < len(nums); i++ {
		if nums[i] > 0 {
			break
		}

		if i > 0 && nums[i] == nums[i-1]{
			continue
		}
		
		left := i+1
		right := len(nums) - 1

		for left < right {
			threeSum := nums[i] + nums[left] + nums[right]

			if threeSum > 0 {
				right-- 
			} else if threeSum < 0  {
				left++
			} else {
				result = append(result, []int{nums[i], nums[left], nums[right]})
				
				left++
				right--
				
				for left < right &&  nums[left] == nums[left-1] {
					left++
				}
			}
		}
	}

	return result

}