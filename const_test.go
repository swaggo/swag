package swag

import "testing"

func TestEvaluateEscapedString(t *testing.T) {
	tests := []struct {
		desc string
		in   string
		want string
	}{
		{desc: "no escapes", in: "hello", want: "hello"},
		{desc: "standard escapes", in: `a\nb\tc\\d\"e`, want: "a\nb\tc\\d\"e"},
		{desc: "valid unicode escape", in: `a\u0041b`, want: "aAb"},
		{desc: "trailing backslash", in: `abc\`, want: "abc"},
		{desc: "single backslash", in: `\`, want: ""},
		{desc: "truncated unicode prefix", in: `abc\u`, want: "abc"},
		{desc: "truncated unicode digits", in: `abc\u004`, want: "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			if got := EvaluateEscapedString(tt.in); got != tt.want {
				t.Errorf("EvaluateEscapedString(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
