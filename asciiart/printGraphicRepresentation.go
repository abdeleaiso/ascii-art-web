package asciiart

import (
	"os"
	"strings"
)

func PrintGraphicRepresentation(input string, banner string) (string, error) {
	if input == "" {
		return "", nil
	}

	// read banner file he return []byte
	fileData, err := os.ReadFile(banner)
	if err != nil {
		return "", err
	}

	// in windows they have \r\n intead of \n
	fileText := strings.ReplaceAll(string(fileData), "\r\n", "\n")

	// split string with \n into slice of strings
	lines := strings.Split(fileText, "\n")

	result, err := TransformToAscii(input, lines)

	return result, err
}
