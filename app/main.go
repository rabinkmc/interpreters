package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: ./your_program.sh tokenize <filename>")
		os.Exit(1)
	}

	command := os.Args[1]

	if command != "tokenize" {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}

	// TODO: Uncomment the code below to pass the first stage
	//
	filename := os.Args[2]

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	mapper := map[rune]string{
		'(': "LEFT_PAREN ( null",
		')': "RIGHT_PAREN ) null",
	}

	for {
		r, _, err := reader.ReadRune()
		if err == io.EOF {
			fmt.Printf("EOF  null\n")
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s\n", mapper[r])
	}
}
