package main

import "testing"

func TestFunction(t *testing.T) {
	source := `
print clock() + 123123123;
`
	handleEvaluate(source)

}
