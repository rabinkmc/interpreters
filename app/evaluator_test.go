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
`
	handleEvaluate(source)
}

func TestEx1(t *testing.T) {
	source := `
(37 + 42 - 21) > (76 - 37) * 2;
print !false;
"baz" + "hello" + "quz" + "bar" == "bazhelloquzbar";
print !false;
`
	handleEvaluate(source)
}

func TestEx2(t *testing.T) {
	source := `
27 - 60 >= -99 * 2 / 99 + 76;
true == true;
("world" == "bar") == ("baz" != "hello");
print true;
`
	handleEvaluate(source)
}
func TestEx3(t *testing.T) {
	source := `print "the expression below is invalid";
49 + "baz";
// print "this should not be printed";
`
	handleEvaluate(source)
}
func TestEx4(t *testing.T) {
	source := `
print "79" + "baz";
print false * (18 + 84);
`
	handleEvaluate(source)
}
