package lexer

import (
	"raja/token"
	"testing"
)

func TestNextToken(t *testing.T) {
	input := `buat lima = 5;
	buat kondisi = benar;
	x + y;
	5 == 5;
	(x, y) => { (x + y) * 10 };
	buat fun = () => {};
	jika (5 > 10) maka { kembalikan 5; } selain { kembalikan 10; }`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.BUAT, "buat"},
		{token.IDENT, "lima"},
		{token.ASSIGN, "="},
		{token.ANGKA, "5"},
		{token.SEMICOLON, ";"},
		{token.BUAT, "buat"},
		{token.IDENT, "kondisi"},
		{token.ASSIGN, "="},
		{token.BENAR, "benar"},
		{token.SEMICOLON, ";"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.SEMICOLON, ";"},
		{token.ANGKA, "5"},
		{token.EQ, "=="},
		{token.ANGKA, "5"},
		{token.SEMICOLON, ";"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.COMMA, ","},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.FUNGSI, "=>"},
		{token.LBRACE, "{"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.ASTERISK, "*"},
		{token.ANGKA, "10"},
		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},
		{token.BUAT, "buat"},
		{token.IDENT, "fun"},
		{token.ASSIGN, "="},
		{token.LPAREN, "("},
		{token.RPAREN, ")"},
		{token.FUNGSI, "=>"},
		{token.LBRACE, "{"},
		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},
		{token.JIKA, "jika"},
		{token.LPAREN, "("},
		{token.ANGKA, "5"},
		{token.GT, ">"},
		{token.ANGKA, "10"},
		{token.RPAREN, ")"},
		{token.MAKA, "maka"},
		{token.LBRACE, "{"},
		{token.BALIK, "kembalikan"},
		{token.ANGKA, "5"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.SELAIN, "selain"},
		{token.LBRACE, "{"},
		{token.BALIK, "kembalikan"},
		{token.ANGKA, "10"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}
