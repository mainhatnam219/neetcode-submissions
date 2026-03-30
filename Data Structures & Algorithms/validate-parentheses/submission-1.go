// key takeaway:
// in golang --> we don't have a proper stack lib 
// so if you want to use top // pop ==> use logic code to handle
// treat the stack like the array (handle array logic)
func isValid(s string) bool {
    stack := []rune{}
    closeToOpen := map[rune]rune{')': '(', ']': '[', '}': '{'}

    for _, c := range s {
        open, exists := closeToOpen[c] 
		if exists {
            if len(stack) > 0 {
                top := stack[len(stack)-1]
                stack = stack[:len(stack)-1] // use slice to pop
                if top != open {
                    return false
                }
            } else {
                return false
            }
        } else {
            stack = append(stack, c)
        }
    }

    return len(stack) == 0
}