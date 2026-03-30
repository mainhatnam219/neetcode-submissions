// idea: hashSet ==> find left neighbor


func longestConsecutive(nums []int) int {
	longest := 0
	numSet := map[int]bool{}

	for _, num := range nums {
        numSet[num] = true
    }
	

	for num := range numSet {
		if _, found := numSet[num-1]; !found {
			length := 1
			for {
                if _, exists := numSet[num+length]; exists {
                    length++
                } else {
                    break
                }
            }
			if length > longest {
                longest = length
            }
		}
	}

	return longest
}
