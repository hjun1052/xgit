package workflow

import "testing"

func TestFirstLine(t *testing.T) {
	in := "feat: add merge command\n\n- add cmd\n"
	if got := firstLine(in); got != "feat: add merge command" {
		t.Fatalf("unexpected first line: %q", got)
	}
}

func TestNormalizeCommitChoice(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{in: "y", want: "y", ok: true},
		{in: "YES", want: "y", ok: true},
		{in: "m", want: "m", ok: true},
		{in: "rewrite", want: "m", ok: true},
		{in: "n", want: "n", ok: true},
		{in: "no", want: "n", ok: true},
		{in: "maybe", want: "", ok: false},
	}
	for _, tc := range tests {
		got, ok := normalizeCommitChoice(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("normalizeCommitChoice(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
