package lexer

import "testing"

func TestTokenizeStringBooleanAndTypeAnnotation(t *testing.T) {
	tokens, err := New(`var message: string = "a\nb"; var ok: boolean = true;`).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}

	expected := []TokenType{
		TokenVar,
		TokenID,
		TokenColon,
		TokenID,
		TokenEq,
		TokenString,
		TokenSemicolon,
		TokenVar,
		TokenID,
		TokenColon,
		TokenID,
		TokenEq,
		TokenTrue,
		TokenSemicolon,
		TokenEOF,
	}

	if len(tokens) != len(expected) {
		t.Fatalf("len(tokens) = %d, want %d", len(tokens), len(expected))
	}

	for i, want := range expected {
		if tokens[i].Type != want {
			t.Fatalf("tokens[%d].Type = %s, want %s", i, tokens[i].Type.String(), want.String())
		}
	}

	if tokens[5].Value != "a\nb" {
		t.Fatalf("string token value = %q, want %q", tokens[5].Value, "a\nb")
	}
}
