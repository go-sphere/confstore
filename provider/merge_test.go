package provider_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/go-sphere/confstore/provider"
	"github.com/go-sphere/confstore/provider/reader"
)

func TestJSONMerge(t *testing.T) {
	base := reader.NewBytes([]byte(`{
		"db":{"primary":{"port":5432,"host":"localhost"}},
		"hosts":["a","b"],"enabled":true,"token":"old","id":9007199254740993,
		"reset":{"old":true}
	}`))
	override := reader.NewBytes([]byte(`{
		"db":{"primary":{"host":"prod"}},"hosts":["c"],"enabled":false,
		"token":null,"reset":null
	}`))
	last := reader.NewBytes([]byte(`{"db":{"primary":{"port":5433}},"reset":{"new":true}}`))
	data, err := provider.NewJSONMerge(base, override, last).Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"db":      map[string]any{"primary": map[string]any{"host": "prod", "port": json.Number("5433")}},
		"hosts":   []any{"c"},
		"enabled": false,
		"token":   nil,
		"id":      json.Number("9007199254740993"),
		"reset":   map[string]any{"new": true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected merge: %s", data)
	}
}

func TestJSONMergeRejectsInvalidSource(t *testing.T) {
	if data, err := provider.NewJSONMerge().Read(t.Context()); err == nil || data != nil {
		t.Fatalf("merge without sources = %s, %v, want error", data, err)
	}
	for _, raw := range []string{"", `{} {}`, `{"bad":`, `{"nested":{"a":1,"a":2}}`} {
		p := provider.NewJSONMerge(reader.NewBytes([]byte("{}")), reader.NewBytes([]byte(raw)))
		data, err := p.Read(t.Context())
		if data != nil || err == nil || !strings.Contains(err.Error(), "source[1]") {
			t.Fatalf("merge with %q = %s, %v, want error identifying source[1]", raw, data, err)
		}
	}
}

func TestJSONMergeStopsOnError(t *testing.T) {
	boom := errors.New("read failed")
	fail := provider.ReaderFunc(func(context.Context) ([]byte, error) { return nil, boom })
	unreachable := provider.ReaderFunc(func(context.Context) ([]byte, error) {
		t.Fatal("unexpected read")
		return nil, nil
	})
	for _, tc := range []struct {
		name   string
		source provider.Provider
		want   error
	}{
		{"read failure", fail, boom},
		{"nil source", nil, provider.ErrNilProvider},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := provider.NewJSONMerge(tc.source, unreachable).Read(t.Context())
			if data != nil || !errors.Is(err, tc.want) {
				t.Fatalf("Read = %s, %v, want %v", data, err, tc.want)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	first := provider.ReaderFunc(func(ctx context.Context) ([]byte, error) {
		cancel()
		return []byte("{}"), nil
	})
	if _, err := provider.NewJSONMerge(first, unreachable).Read(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Read = %v, want cancellation", err)
	}
}
