package provider

import (
	"context"
	"os"
	"strings"
	"testing"
)

type fixedProvider struct{ b []byte }

func (f fixedProvider) Read(ctx context.Context) ([]byte, error) { return f.b, nil }

func TestExpandEnv(t *testing.T) {
	t.Setenv("FOO", "BAR")
	t.Setenv("EMPTY", "")
	t.Setenv("NESTED", "${FOO}")
	for _, tc := range []struct{ name, in, want string }{
		{"placeholder", "value=${FOO}", "value=BAR"},
		{"repeated", "${FOO}${FOO}", "BARBAR"},
		{"set but empty", "value=${EMPTY}", "value="},
		{"value is not expanded again", "${NESTED}", "${FOO}"},
		{"no placeholder", "no-vars", "no-vars"},
		{"bare name", "pa$FOO", "pa$FOO"},
		{"bcrypt hash", "$2a$10$N9qo8uLOickgx2", "$2a$10$N9qo8uLOickgx2"},
		{"double dollar", "a$$b", "a$$b"},
		{"default syntax", "${FOO:-x}", "${FOO:-x}"},
		{"unclosed", "{\"a\":\"${FOO\"}", "{\"a\":\"${FOO\"}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewExpandEnv(fixedProvider{b: []byte(tc.in)}).Read(t.Context())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// TestExpandEnvUnsetVariable pins that a forgotten variable stops the load
// instead of becoming an empty value, and that the error names each one once
// without quoting the configuration.
func TestExpandEnvUnsetVariable(t *testing.T) {
	for _, name := range []string{"CONFSTORE_UNSET_A", "CONFSTORE_UNSET_B"} {
		t.Setenv(name, "") // restores the original value after the test
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	raw := "${CONFSTORE_UNSET_A} ${CONFSTORE_UNSET_B} ${CONFSTORE_UNSET_A} secret"
	got, err := NewExpandEnv(fixedProvider{b: []byte(raw)}).Read(t.Context())
	if err == nil {
		t.Fatalf("got %q, want an error", got)
	}
	if msg := err.Error(); !strings.HasSuffix(msg, "CONFSTORE_UNSET_A, CONFSTORE_UNSET_B") || strings.Contains(msg, "secret") {
		t.Fatalf("error = %q, want both names once and no configuration text", msg)
	}
}

func TestExpandCustomLookup(t *testing.T) {
	t.Setenv("HOST", "environment")
	values := map[string]string{"HOST": "local", "PORT": ""}
	p := NewExpand(fixedProvider{b: []byte("${HOST}:${PORT}")}, func(key string) (string, bool) {
		v, ok := values[key]
		return v, ok
	})
	if data, err := p.Read(t.Context()); err != nil || string(data) != "local:" {
		t.Fatalf("Read = %q, %v, want local:", data, err)
	}
	delete(values, "HOST")
	if data, err := p.Read(t.Context()); data != nil || err == nil || !strings.Contains(err.Error(), "HOST") {
		t.Fatalf("Read = %q, %v, want missing HOST", data, err)
	}
}
