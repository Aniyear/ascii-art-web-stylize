package processor

func PrintString(lines []string, str string) string { //PRINTING STRING

	var output [8]string
	var result string

	if str == "" {
		return "\n"
	}

	for _, char := range str {
		if char >= 32 && char < 127 {
			output = PrintLines(int(char), lines, output)
		} 
	}

	for _, str := range output {
		result+=str + "\n"
	}
	return result
}
	

func PrintLines(char int, lines []string, output [8]string) [8]string { //CREATION OF ASCII ART

	start := (char - 32) * 9

	c := 0

	for i := start + 1; i <= start + 8; i++ {
		if i < len(lines) {
			output[c] += lines[i]
		}
		c++
	}

	return output
}

