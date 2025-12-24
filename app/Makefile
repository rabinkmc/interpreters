.PHONY: tokenize parse clean
app: *.go
	go build -o app

tokenize: app
	./app tokenize test.lox
parse: app
	./app parse test.lox
clean:
	rm -f app
