package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"
	PRIMER  = "primer"

	// Identifiers
	IDENT = "IDENT" // add, foobar, x, y, ...
	ANGKA = "ANGKA" // 1343456
	// Operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	BANG     = "!"
	ASTERISK = "*"
	SLASH    = "/"

	LT = "<"
	GT = ">"

	EQ     = "=="
	NOT_EQ = "!="
	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	LPAREN    = "("
	RPAREN    = ")"
	LBRACE    = "{"
	RBRACE    = "}"
	// Keywords
	FUNGSI = "=>"
	BUAT   = "BUAT"
	BENAR  = "BENAR"
	SALAH  = "FALSE"
	JIKA   = "JIKA"
	MAKA   = "MAKA"
	SELAIN = "SELAIN"
	BALIK  = "KEMBALIKAN"
)

var keywords = map[string]TokenType{
	"primer":     PRIMER,
	"buat":       BUAT,
	"benar":      BENAR,
	"salah":      SALAH,
	"jika":       JIKA,
	"maka":       MAKA,
	"selain":     SELAIN,
	"kembalikan": BALIK,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
