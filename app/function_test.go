package main

import "testing"

func TestFunction(t *testing.T) {
	source := `
print clock();
`
	handleEvaluate(source)

}
