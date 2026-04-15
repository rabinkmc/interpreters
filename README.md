## Why

The main aim of this project is to have a better grasp of Parsings, Scanning,
Building and Evaluating Abstract Syntax Tree. Besides that, it is a fun
challenge to improve your programming ability. To build a programming language
itself, you would need to understand trees, recursion, arrays and hashmaps.
Also, you would have to design the lexical scope and environment itself. So, a
simple variable assignment and understanding how it works behind the scene is
interesting. To put it shortly, writing a little scripting language is a great
little exercise. 

Also, I am not writing a language from a scratch or without a reference. I am
following, [Crafting Interpreters](https://craftinginterpreters.com/). It's a
great easy introduction to compilers and there is detailed code reference for
you to build your own programming lanuage. Robert Nystorm uses Java, but I have
just written the same code in Golang. In some cases, there isn't exactly a one
to one translation but it is very close. Also, this project was completed as a
part of Codecrafters challenge.

Example program: Fibonacci Sequence
```
fun fib(n){
 if (n < 2) {
    return n;
 }
 return fib(n-1) + fib(n-2);
}

var total = 0;
for (var i = 0 ; i < 10; i = i + 1) {
    var curr = fib(i);
    total = total + curr;
    print "curr";
    print curr;
    print "total";
    print total;
}

```
