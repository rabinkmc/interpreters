package main

import "testing"

func TestControlFlow1(t *testing.T) {
	source := `
if (true) print "bar";
`
	handleEvaluate(source)
}

func TestControlFlow2(t *testing.T) {
	source := `
if (true){
print "block body";
} 
`
	handleEvaluate(source)
}

func TestControlFlow3(t *testing.T) {
	source := `
var a = false;
if (a = true) {
  print (a == true);
}
`
	handleEvaluate(source)
}

func TestControlFlow4(t *testing.T) {
	source := `
var stage = "unknown";
var age = 50;
if (age < 18) { stage = "child"; }
if (age >= 18) { stage = "adult"; }
print stage;

var isAdult = age >= 18;
if (isAdult) { print "eligible for voting: true"; }
if (!isAdult) { print "eligible for voting: false"; }
`
	handleEvaluate(source)
}
