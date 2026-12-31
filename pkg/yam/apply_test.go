package yam

import (
	"strings"
	"testing"

	"github.com/chainguard-dev/yam/pkg/yam/formatted"
	"github.com/stretchr/testify/require"
)

func TestApplyFormattingLongLines(t *testing.T) {
	value := strings.Repeat("a", 70_000)
	cases := []struct {
		name  string
		input string
		trim  bool
	}{
		{
			name:  "trim trailing whitespace",
			input: "before: 1\nlong: " + value + "\nafter: 2\n",
			trim:  true,
		},
		{
			name:  "indent nested mapping",
			input: "outer:\n  before: 1\n  long: " + value + "\n  after: 2\n",
		},
		{
			name:  "indent mapping in sequence",
			input: "- before: 1\n  long: " + value + "\n  after: 2\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := applyFormatting(strings.NewReader(tc.input), FormatOptions{
				EncodeOptions:          formatted.EncodeOptions{Indent: 2},
				TrimTrailingWhitespace: tc.trim,
			})
			require.NoError(t, err)
			require.Equal(t, len(tc.input), out.Len())
			require.Equal(t, tc.input, out.String())
		})
	}
}

func TestApplyFormattingInvalidYAMLAfterLongLine(t *testing.T) {
	input := "before: 1\nlong: " + strings.Repeat("a", 70_000) + "\nafter: [\n"
	_, err := applyFormatting(strings.NewReader(input), FormatOptions{TrimTrailingWhitespace: true})
	require.Error(t, err)
}

func TestTrimTrailingWhitespace(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", ""},
		{"\n\n", "\n\n"},
		{"a \t\r\n \t\r\nb\t", "a\n\nb\n"},
		{"a \r", "a\n"},
		{"a\r\r\n", "a\r\n"},
	} {
		require.Equal(t, tc.want, string(trimTrailingWhitespace([]byte(tc.input))), "input %q", tc.input)
	}
}
