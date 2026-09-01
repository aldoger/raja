package annotation

import (
	"raja/lexer"
	"raja/token"
)

type Annotation struct {
	Lexer *lexer.Lexer
}

func New(l *lexer.Lexer) *Annotation {
	return &Annotation{Lexer: l}
}

func (a *Annotation) ReadMainAnnotationProgram(input string) bool {
	tok := a.Lexer.NextToken()

	if tok.Type == token.PRIMER {
		return tok.Literal == "primer"
	}

	return false
}

func ReadOtherAnnotationProgram(input string, name ...string) []string {
	l := lexer.New(input)

	var annotations []string

	for {
		tok := l.NextToken()

		if tok.Type == token.EOF {
			break
		}

		if tok.Type != token.PRIMER {
			continue
		}

		for _, n := range name {
			if tok.Literal == n {
				annotations = append(annotations, tok.Literal)
			}
		}
	}

	return annotations
}
