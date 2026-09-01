package annotation_test

import (
	"raja/annotation"
	"raja/lexer"
	"testing"
)

func TestReadMainAnnotation(t *testing.T) {
	input := `[primer]
	buat num = 12; `
	l := lexer.New(input)
	a := annotation.New(l)
	got := a.ReadMainAnnotationProgram(input)
	if !got {
		t.Errorf("expected [primer] annotation to be detected, got %v", got)
	}
}
