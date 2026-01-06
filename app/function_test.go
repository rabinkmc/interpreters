package main

import "testing"

func TestFn1(t *testing.T) {
	source := `
print clock();
`
	handleEvaluate(source)

}

func TestFn2(t *testing.T) {
	source := `
fun foo() {
  print 7;
}
foo();
`
	handleEvaluate(source)
}

func TestFn3(t *testing.T) {
	source := `
fun foo() {}
print foo;
`
	handleEvaluate(source)
}

func TestFn4(t *testing.T) {
	source := `
fun cumulative_sum() {
    var n = 10;  // Fixed value
    var total = 0;
    var i = 1;
    while (i <= n) {
        total = total + i;
        i = i + 1;
    }
    print "The cumulative sum from 1 to 10 is: ";
    print total;
}

cumulative_sum();
`
	handleEvaluate(source)
}
