package store

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/human-in-command/visum/internal/core"
)

func TestBriefPartMissingWarning(t *testing.T) {
	tr, err := core.NewTranslator("en")
	if err != nil {
		t.Fatalf("NewTranslator: %v", err)
	}

	cases := []struct {
		name string
		msg  string
		want string
	}{
		{
			name: "short ASCII unchanged",
			msg:  "boom",
			want: "boom",
		},
		{
			name: "exact 120 ASCII runes unchanged",
			msg:  strings.Repeat("x", 120),
			want: strings.Repeat("x", 120),
		},
		{
			name: "long ASCII truncated to 120 runes",
			msg:  strings.Repeat("x", 150),
			want: strings.Repeat("x", 120),
		},
		{
			name: "accented UTF-8 straddling byte 120",
			msg:  "a" + strings.Repeat("é", 130),
			want: "a" + strings.Repeat("é", 119),
		},
		{
			name: "CJK straddling byte 120",
			msg:  "ab" + strings.Repeat("中", 130),
			want: "ab" + strings.Repeat("中", 118),
		},
		{
			name: "emoji straddling byte 120",
			msg:  "abc" + strings.Repeat("😀", 130),
			want: "abc" + strings.Repeat("😀", 117),
		},
		{
			name: "multi-byte string under 120 runes but over 120 bytes stays intact",
			msg:  "a" + strings.Repeat("é", 80),
			want: "a" + strings.Repeat("é", 80),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := briefPartMissingWarning(tr, "regles", errors.New(tc.msg))
			if !utf8.ValidString(got) {
				t.Fatalf("warning is not valid UTF-8: %q", got)
			}
			wantFull := tr.T("msg.services_brief.part_missing",
				core.StringParam("partie", tr.Name(core.CategoryKeys, "regles")),
				core.StringParam("erreur", "error: "+tc.want))
			if got != wantFull {
				t.Fatalf("got %q, want %q", got, wantFull)
			}
		})
	}
}
