func min(a, b int) int {
    if a < b {
        return a
    }

    return b
}

func maxArea(heights []int) int {
	left := 0
	right := len(heights) - 1
	res := 0

	for left < right {
		area := min(heights[left], heights[right]) * (right - left)

		if area > res {
			res = area
		}

		if heights[left] <= heights[right] {
            left++
        } else {
            right--
        }
	}

	return res
}
