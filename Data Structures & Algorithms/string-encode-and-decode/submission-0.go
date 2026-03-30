// using a length-prefixing technique. 
type Solution struct{}

// Encodes a list of strings to a single string.
func (s *Solution) Encode(strs []string) string {
	var encodedString strings.Builder 
	for _, str := range strs {
		encodedString.WriteString(strconv.Itoa(len(str)))
		encodedString.WriteString("#")
		encodedString.WriteString(str)
	}
	return encodedString.String()
}

func (s *Solution) Decode(encoded string) []string {
	var result []string
	var i int
	i = 0
	for i < len(encoded){
		var j int
		j = i
		// Find the end of the length prefix (marked by '#')
		for encoded[j] != '#' {
			j++
		}

		// Extract and convert the length substring to an integer
		length, _ := strconv.Atoi(encoded[i:j])
		i = j + 1

		// Extract the original string using the length
		str := encoded[i : i+length]
		result = append(result, str)

		i += length

	}



	return result
}