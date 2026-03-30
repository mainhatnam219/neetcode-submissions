func hasDuplicate(nums []int) bool {
    seen := make(map[int]bool)

	for _, num := range nums {
		if val, exists := seen[num]; exists {
			fmt.Println(val)
			return true
		}
    	seen[num] = true
	}

	return false
}
