package renderer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/moepig/dd-conf-gen/internal/providers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// Renders strings through quote and decodes the YAML, requiring exact string values without additional fields or scalar type conversion.
func TestQuoteRoundTrip(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "quote.tmpl")
	require.NoError(t, os.WriteFile(path, []byte("value: {{ (index .Resources 0).Host | quote }}\n"), 0600))
	compiled, err := Compile(context.Background(), path)
	require.NoError(t, err)
	for name, value := range map[string]string{
		"empty":                  "",
		"boolean":                "true",
		"null":                   "null",
		"number":                 "00123",
		"secret reference":       "ENC[production/team/redis;password]",
		"quotes and backslashes": "\"quoted\" \\ path",
		"newlines":               "first\nsecond\r\nthird\r",
		"control characters":     "\x00\x01\t\x1b\x7f",
		"unicode":                "日本語 😀\u0085\u2028\u2029",
		"YAML structure":         "value: # comment\nother: [injected]\n---\n- item",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := compiled.Render(context.Background(), TemplateData{Resources: []providers.Resource{{Host: value}}})
			require.NoError(t, err)
			var decoded map[string]interface{}
			require.NoError(t, yaml.Unmarshal(data, &decoded))
			assert.Equal(t, map[string]interface{}{"value": value}, decoded)
		})
	}
}

func FuzzTagConfiguration(f *testing.F) {
	path := filepath.Join(f.TempDir(), "tags.tmpl")
	require.NoError(f, os.WriteFile(path, []byte("tags:\n{{ range $key, $value := (index .Resources 0).Tags }}  {{ $key | quote }}: {{ $value | quote }}\n{{ end }}"), 0600))
	compiled, err := Compile(context.Background(), path)
	require.NoError(f, err)
	f.Add("env", "00123")
	f.Add("true", "x:\nother: false")
	f.Add("地域", "")
	f.Fuzz(func(t *testing.T, key, value string) {
		if key == "" || len(key) > 128 || len(value) > 256 || !utf8.ValidString(key) || !utf8.ValidString(value) {
			return
		}
		tags := map[string]string{"service": "db", key: value}
		data, err := compiled.Render(context.Background(), TemplateData{Resources: []providers.Resource{{Tags: tags}}})
		require.NoError(t, err)
		var got map[string]any
		require.NoError(t, yaml.Unmarshal(data, &got))
		expected := map[string]any{"service": "db", key: value}
		require.Equal(t, map[string]any{"tags": expected}, got)
	})
}
