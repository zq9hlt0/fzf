package fzf

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// Verify field boundaries against the text fzf actually displays, rather than
// against another implementation of the ANSI-aware tokenizer.
func TestTokenizeAnsiVisibleFieldParity(t *testing.T) {
	semicolon := ";"
	cases := []struct {
		text      string
		delimiter Delimiter
	}{
		{"foo;bar;baz", Delimiter{str: &semicolon}},
		{"é;東京;élan", Delimiter{str: &semicolon}},
		{"foo::bar:::baz", delimiterRegexp("[:]+")},
		{"foo  bar baz", Delimiter{}},
		{"  foo\tbar  baz ", Delimiter{}},
		{"foo||bar||baz", delimiterRegexp(`\|\|`)},
		{"é東京字", delimiterRegexp("東")},
	}
	sequences := []string{
		"\x1b[1;31m",
		"\x1b[0m",
		"\x1b[38;5;44m",
		"\x1b]8;;https://example.org/a;b\x1b\\",
		"\x1b]8;;\x1b\\",
		"x\b",
	}
	visibleFields := func(tokens []Token) []string {
		fields := make([]string, len(tokens))
		for i, tok := range tokens {
			fields[i], _, _ = extractColor(tok.text.ToString(), nil, nil)
		}
		return fields
	}

	rng := rand.New(rand.NewSource(5006))
	for _, tc := range cases {
		for iteration := 0; iteration < 100; iteration++ {
			runes := []rune(tc.text)
			insertions := make([][]string, len(runes)+1)
			for i := 0; i < 4; i++ {
				at := rng.Intn(len(insertions))
				insertions[at] = append(insertions[at], sequences[rng.Intn(len(sequences))])
			}
			var input strings.Builder
			for i, seqs := range insertions {
				for _, seq := range seqs {
					input.WriteString(seq)
				}
				if i < len(runes) {
					input.WriteRune(runes[i])
				}
			}
			line := input.String()
			plain, _, _ := extractColor(line, nil, nil)
			want := visibleFields(Tokenize(plain, tc.delimiter))
			got := visibleFields(tokenizeAnsi(line, tc.delimiter))
			if !slices.Equal(got, want) {
				t.Fatalf("text %q: got %q, want %q", line, got, want)
			}
		}
	}
}
