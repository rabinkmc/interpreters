package main

func IsDigit(ch uint8) bool {
	return ch >= '0' && ch <= '9'
}

func IsWhiteSpace(ch byte) bool {
	return ch == '\n' || ch == '\r' || ch == '\t' || ch == ' '
}

func IsSingleToken(ch byte) bool {
	tokens := []byte{'(', ')', '{', '}', ',', '.', '-', '+', ';', '/', '*'}
	for _, token := range tokens {
		if ch == token {
			return true
		}
	}
	return false
}
