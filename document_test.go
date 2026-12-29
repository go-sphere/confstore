package confstore_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/go-sphere/confstore"
	"github.com/go-sphere/confstore/codec"
	"github.com/go-sphere/confstore/provider"
	"github.com/go-sphere/confstore/provider/reader"
)

func TestDocumentSnapshot(t *testing.T) {
	raw := []byte(`{"db":{"hosts":["primary"],"id":9007199254740993},"db.id":42}`)
	reads := 0
	p := provider.ReaderFunc(func(ctx context.Context) ([]byte, error) {
		reads++
		return raw, nil
	})
	doc, err := confstore.Open(p, codec.JsonCodec())
	if err != nil {
		t.Fatal(err)
	}
	clear(raw)
	type database struct {
		Hosts []string
		ID    int64
	}
	db, err := confstore.Get[database](doc, "db")
	if err != nil || len(db.Hosts) != 1 || db.ID != 9007199254740993 {
		t.Fatalf("db = %+v, %v", db, err)
	}
	db.Hosts[0] = "changed"
	hosts, err := confstore.Get[[]string](doc, "db", "hosts")
	if err != nil || len(*hosts) != 1 || (*hosts)[0] != "primary" {
		t.Fatalf("hosts = %v, %v", hosts, err)
	}
	id, err := confstore.Get[int](doc, "db.id")
	if err != nil || *id != 42 {
		t.Fatalf("literal key = %v, %v", id, err)
	}
	if reads != 1 {
		t.Fatalf("read source %d times, want once", reads)
	}
}

func TestDocumentLookupErrors(t *testing.T) {
	p := reader.NewBytes([]byte(`{"db":{"port":5432,"extra":true,"replica":null},"other":1}`))
	doc, err := confstore.Open(p, codec.StrictJsonCodec())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := confstore.Get[struct{ Port int }](doc, "db"); got != nil || err == nil || !strings.Contains(err.Error(), "extra") {
		t.Fatalf("db = %v, %v, want unknown field extra", got, err)
	}
	if got, err := confstore.Get[int](doc, "db", "port"); err != nil || *got != 5432 {
		t.Fatalf("port = %v, %v", got, err)
	}
	if got, err := confstore.Get[*string](doc, "db", "replica"); err != nil || got == nil || *got != nil {
		t.Fatalf("replica = %v, %v, want explicit null", got, err)
	}
	if got, err := confstore.Get[int](doc, "db", "other"); got != nil || !errors.Is(err, confstore.ErrPathNotFound) {
		t.Fatalf("missing = %v, %v, want ErrPathNotFound", got, err)
	}
	for _, key := range []string{"port", "replica"} {
		if got, err := confstore.Get[int](doc, "db", key, "child"); got != nil || err == nil || errors.Is(err, confstore.ErrPathNotFound) {
			t.Fatalf("traverse %q = %v, %v, want non-object error", key, got, err)
		}
	}
	var typeErr *json.UnmarshalTypeError
	if got, err := confstore.Get[string](doc, "db", "port"); got != nil || !errors.As(err, &typeErr) {
		t.Fatalf("port = %v, %v, want type error", got, err)
	}
}

func TestOpenRejectsInvalidDocuments(t *testing.T) {
	for _, input := range []string{`null`, `[]`, `{"db":`, `{"db":{"a":1,"a":2}}`} {
		doc, err := confstore.Open(reader.NewBytes([]byte(input)), codec.StrictJsonCodec())
		if err == nil || doc != nil {
			t.Fatalf("Open(%q) = %v, %v, want error", input, doc, err)
		}
	}
}

func TestOpenWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p := provider.ReaderFunc(func(ctx context.Context) ([]byte, error) { return nil, ctx.Err() })
	if doc, err := confstore.OpenWithContext(ctx, p, codec.JsonCodec()); doc != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("OpenWithContext = %v, %v, want context.Canceled", doc, err)
	}
}

type destructiveValue struct{}

func (*destructiveValue) UnmarshalJSON(data []byte) error {
	clear(data)
	return nil
}

func TestDocumentIsolatesCustomUnmarshalers(t *testing.T) {
	doc, err := confstore.Open(reader.NewBytes([]byte(`{"port":5432}`)), codec.JsonCodec())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := confstore.Get[destructiveValue](doc, "port"); err != nil {
		t.Fatal(err)
	}
	if got, err := confstore.Get[int](doc, "port"); err != nil || *got != 5432 {
		t.Fatalf("port after custom unmarshal = %v, %v", got, err)
	}
}
