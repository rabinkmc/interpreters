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

func IsAlpha(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		ch == '_'
}

func IsAlphaNumeric(ch byte) bool {
	return IsAlpha(ch) || IsDigit(ch)
}

func ReservedWords(identifier string) *Token {
	reserve_words := map[string]Token{
		"and":    {token: "and", id: "AND", content: "null"},
		"else":   {token: "else", id: "ELSE", content: "null"},
		"class":  {token: "class", id: "CLASS", content: "null"},
		"false":  {token: "false", id: "FALSE", content: "null"},
		"for":    {token: "for", id: "FOR", content: "null"},
		"fun":    {token: "fun", id: "FUN", content: "null"},
		"if":     {token: "if", id: "IF", content: "null"},
		"nil":    {token: "nil", id: "NIL", content: "null"},
		"or":     {token: "or", id: "OR", content: "null"},
		"print":  {token: "print", id: "PRINT", content: "null"},
		"return": {token: "return", id: "RETURN", content: "null"},
		"super":  {token: "super", id: "SUPER", content: "null"},
		"this":   {token: "this", id: "THIS", content: "null"},
		"true":   {token: "true", id: "TRUE", content: "null"},
		"var":    {token: "var", id: "VAR", content: "null"},
		"while":  {token: "while", id: "WHILE", content: "null"},
	}
	if token, exists := reserve_words[identifier]; exists {
		return &token
	} else {
		return nil
	}

}
