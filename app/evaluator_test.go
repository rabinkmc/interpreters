package main

import "testing"

func TestEval1(t *testing.T) {
	source := `
print "world" + "baz" + "bar";
print 27 - 26;
print "bar" == "quz";
`
	handleEvaluate(source)
}

func TestEval2(t *testing.T) {
	source := `
print "hello"; print true;
print false;
print "bar"; print 43;
`
	handleEvaluate(source)
}

func TestEval3(t *testing.T) {
	source := `
print 81;
    print 81 + 46;
        print 81 + 46 + 19;
`
	handleEvaluate(source)
}

func TestEval4(t *testing.T) {
	source := `
	// this should be ignored
print true != true;
print "36
10
78
";
// this should be ignored

print "There should be an empty line above this.";
print;
`
	handleEvaluate(source)
}
