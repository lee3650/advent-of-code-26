package common

import (
	"flag"
	"log"
	"os"
	"strings"
)

func ReadInputFile() string {
	input := flag.String("input", "", "Input file name")
	flag.Parse()

	if input == nil || *input == "" {
		log.Fatalf("missing input file!")
	}

	result, err := ReadFile(*input)
	if err != nil {
		log.Fatalf("failed to read file %v\n", err)
	}

	return result
}

func ReadFile(name string) (string, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}
