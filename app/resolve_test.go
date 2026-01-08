package main

import "testing"

func TestR1(t *testing.T) {
	source := `
fun global() {
  print "global";
}

{
  fun f() {
    global();
  }

  f();

  fun global() {
    print "local";
  }

  f();
}
`
	handleEvaluate(source)
}

func TestR2(t *testing.T) {
	source := `
var x = "global";

fun outer() {
  var x = "outer";

  fun middle() {
    fun inner() {
      print x;
    }

    inner();

    var x = "middle";

    inner();
  }

  middle();
}
outer();
`
	handleEvaluate(source)
}

func TestR3(t *testing.T) {
	source := `
var count = 0;

{
  fun makeCounter() {
    fun counter() {
      count = count + 1;
      print count;
    }
    return counter;
  }

  var counter1 = makeCounter();
  counter1();
  counter1();

  var count = 0;

  counter1();
}
`
	handleEvaluate(source)
}

func TestR4(t *testing.T) {
	source := `
{
	var a = "rabin";
	var a = "ayid";
}
`
	handleEvaluate(source)
}
