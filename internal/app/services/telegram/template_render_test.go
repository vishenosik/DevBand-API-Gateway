package telegram

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRenderTemplate(t *testing.T) {
	t.Parallel()

	t.Run("incident", func(t *testing.T) {
		t.Parallel()

		text, err := RenderTemplate(
			"{{.ServiceName}}: {{.PreviousStatus}} → {{.Status}} ({{.FailedProbesList}})",
			SampleTemplateData(),
		)
		require.NoError(t, err)
		require.Equal(t, "api-gateway: healthy → down (https://example.com/health)", text)
	})

	t.Run("invalid template", func(t *testing.T) {
		t.Parallel()

		_, err := RenderTemplate("{{.Missing", SampleTemplateData())
		require.Error(t, err)
	})

	t.Run("duty sample", func(t *testing.T) {
		t.Parallel()

		text, err := RenderTemplate(fallbackDutyTemplate, SampleDutyTemplateData())
		require.NoError(t, err)
		require.Contains(t, text, "01.06.2024")
		require.Contains(t, text, "@dev_user")
		require.Contains(t, text, "Разработчик")
		require.Contains(t, text, "QA")
		require.Contains(t, text, "Пётр Петров")
	})
}

func TestTelegramMention(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		username    string
		displayName string
		want        string
	}{
		{name: "without at", username: "dev_user", displayName: "Ivan", want: "@dev_user"},
		{name: "with at", username: "@dev_user", displayName: "Ivan", want: "@dev_user"},
		{name: "whitespace and at", username: " @dev_user ", displayName: "Ivan", want: "@dev_user"},
		{name: "empty falls back", username: "", displayName: "Ivan <ops>", want: "Ivan &lt;ops&gt;"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, telegramMention(tc.username, tc.displayName))
		})
	}
}
