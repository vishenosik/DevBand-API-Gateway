package webpush

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeVAPIDSubject(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "email only",
			input: "user@example.com",
			want:  "user@example.com",
		},
		{
			name:  "mailto prefix stripped",
			input: "mailto:user@example.com",
			want:  "user@example.com",
		},
		{
			name:  "https url kept",
			input: "https://dashboard.example.com",
			want:  "https://dashboard.example.com",
		},
		{
			name:  "empty defaults",
			input: "",
			want:  "ops@example.com",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, normalizeVAPIDSubject(tc.input))
		})
	}
}
