package processor

import (
	// "crypto/sha256"
	"fmt"
	"os"
	"strings"
)

// func hashFile(fileName string) string {
// 	fullFilePath := "./banners/" + fileName + ".txt"

// 	fileContent, err := os.ReadFile(fullFilePath) 
// 	if err != nil {
// 		fmt.Printf("Error: Could not read file '%s' into memory. Details: %v\n", fullFilePath, err)
// 		os.Exit(1)
// 	}

// 	hashInBytesArray := sha256.Sum256(fileContent)
// 	return fmt.Sprintf("%x", hashInBytesArray)
// }

func ConvertAscii(str, artStyle string) (string, error) {
	str = strings.ReplaceAll(str, "\\n", "\n")
	input := strings.Split(str, "\n")
	var result string

	if !isValid(str) {
		return "", fmt.Errorf("Invalid characters!")
	}

	trimmedInput := strings.Trim(strings.Join(input, ""), "\n")
	if trimmedInput == "" && len(input) > 0 {
		input = input[:len(input)-1]
	}
	
	// STYLE PROCESSING
	// expected := map[string]string{ // hashing the files
	// 	"standard":   "e194f1033442617ab8a78e1ca63a2061f5cc07a3f05ac226ed32eb9dfd22a6bf",
	// 	"shadow":     "26b94d0b134b77e9fd23e0360bfd81740f80fb7f6541d1d8c5d85e73ee550f73",
	// 	"thinkertoy": "64285e4960d199f4819323c4dc6319ba34f1f0dd9da14d07111345f5d76c3fa3",
	// }

	// if expected[artStyle] != hashFile(artStyle) {
	// 	return "Error, the " + artStyle + ".txt was changed!"
	// }

	content, err := os.ReadFile("./banners/" + artStyle + ".txt")
	if err != nil {
        return "", fmt.Errorf("cannot read banner file")
    }
	text := string(content)
	text = strings.ReplaceAll(text, "\r", "")
	lines := strings.Split(text, "\n")

	// PRINTING
	for _, str := range input {
		result+=PrintString(lines, str)
	}
	return result, nil
}

// func PrintAscii(str, artStyle string) {
// 	// INPUT PREPROCESSING
// 	// str = strings.ReplaceAll(str, "\\s", " ")
// 	// str = strings.ReplaceAll(str, "\\t", "   ")
// 	// str = strings.ReplaceAll(str, "\\!", "!")
// 	str = strings.ReplaceAll(str, "\\n", "\n")
// 	input := strings.Split(str, "\n")

// 	if !isValid(str) {
// 		fmt.Println("Invalid characters!")
// 		return
// 	}

// 	trimmedInput := strings.Trim(strings.Join(input, ""), "\n")
// 	if trimmedInput == "" && len(input) > 0 {
// 		input = input[:len(input)-1]
// 	}

// 	// if input[0] == "\n" {
// 	// 	input = input[1:]
// 	// }

// 	// STYLE PROCESSING
// 	expected := map[string]string{ // hashing the files
// 		"standard":   "e194f1033442617ab8a78e1ca63a2061f5cc07a3f05ac226ed32eb9dfd22a6bf",
// 		"shadow":     "26b94d0b134b77e9fd23e0360bfd81740f80fb7f6541d1d8c5d85e73ee550f73",
// 		"thinkertoy": "64285e4960d199f4819323c4dc6319ba34f1f0dd9da14d07111345f5d76c3fa3",
// 	}

// 	if expected[artStyle] != hashFile(artStyle) {
// 		fmt.Println("Error, the " + artStyle + ".txt was changed!")
// 		return
// 	}

// 	content, err := os.ReadFile("./banners/" + artStyle + ".txt")
// 	if err != nil {
// 		fmt.Println("Error when reading a file:", err)
// 		return
// 	}
// 	text := string(content)
// 	text = strings.ReplaceAll(text, "\r", "")
// 	lines := strings.Split(text, "\n")

// 	// PRINTING
// 	for _, str := range input {
// 		PrintString(lines, str)
// 	}
// }

func isValid(str string) bool {
	for _, char := range str {
		if char < 32 || char >= 127 {
			if char != '\r' && char != '\n' {
				return false
			}
		}
	}
	return true
}
