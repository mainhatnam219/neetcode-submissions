func isAlphanumeric(c byte) bool {
    return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

func isPalindrome(s string) bool {
	s = strings.ToLower(s)
    left := 0
    right := len(s)-1

	for left < right {
		for left < right && !isAlphanumeric(s[left]) {
            left++
        }

		for left < right && !isAlphanumeric(s[right]) {
            right--
        }

		if s[left] != s[right]{
			return false
		}
		
		left++
        right --
	}

	return true
}
