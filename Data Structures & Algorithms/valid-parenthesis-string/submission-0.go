func checkValidString(s string) bool {
    openStack := []int{}
    starStack := []int{}

    for i, ch := range s {
        switch ch {
            case '(':
              openStack = append(openStack, i)
            case '*':
              starStack = append(starStack, i)
            case ')':
                if len(openStack) > 0 {
                    openStack = openStack[:len(openStack)-1] 
                } else if len(starStack) > 0 {
                    starStack = starStack[:len(starStack)-1] 
                } else {
                    return false 
                }
        }
    }

     for len(openStack) > 0 && len(starStack) > 0 {
        openIdx := openStack[len(openStack)-1]
        starIdx := starStack[len(starStack)-1]

        if openIdx > starIdx {
            return false 
        }

        openStack = openStack[:len(openStack)-1]
        starStack = starStack[:len(starStack)-1]
    }

    return len(openStack) == 0

    
}
