package telegram

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseBotCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		text    string
		wantCmd string
		wantArg string
	}{
		{name: "duty", text: "/duty", wantCmd: "duty"},
		{name: "duty with bot name", text: "/duty@ops_bot", wantCmd: "duty"},
		{name: "duty uppercase", text: "/DUTY", wantCmd: "duty"},
		{name: "start with key", text: "/start secret", wantCmd: "start", wantArg: "secret"},
		{name: "not a command", text: "hello", wantCmd: ""},
		{name: "empty", text: "", wantCmd: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cmd, arg := parseBotCommand(tc.text)
			require.Equal(t, tc.wantCmd, cmd)
			require.Equal(t, tc.wantArg, arg)
		})
	}
}
