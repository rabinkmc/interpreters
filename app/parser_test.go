package main

import (
	"fmt"
	"os"
	"testing"
)

func TestParser(t *testing.T) {
	file, err := os.Open("test.lox")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()
	got := handleParse(file)
	expected := "(group true (group false))"
	if got != expected {
		t.Fatalf("\n%#v %#v\n", got, expected)
	}
}
