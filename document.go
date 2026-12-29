package confstore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-sphere/confstore/codec"
	"github.com/go-sphere/confstore/provider"
)

// ErrPathNotFound indicates a missing object key in [Get]. An explicit JSON
// null is present and decodes according to the target type.
var ErrPathNotFound = errors.New("configuration path not found")

// Document is a snapshot of a JSON object. Use [Open] or [OpenWithContext]
// to create one and [Get] to decode individual sections. The zero value has
// no keys. Concurrent lookups are safe if the decoder supports them.
type Document struct {
	fields  map[string]json.RawMessage
	decoder codec.Decoder
}

// Open reads a JSON object once using [context.Background]. Use
// [codec.JsonCodec] or [codec.StrictJsonCodec]. Open the source again to
// pick up changes. See [OpenWithContext] for validation and error behavior.
//
//	doc, err := confstore.Open(p, codec.StrictJsonCodec())
func Open(p provider.Provider, c codec.Codec) (*Document, error) {
	return OpenWithContext(context.Background(), p, c)
}

// OpenWithContext reads p with ctx and decodes the top-level JSON object
// into a map of [json.RawMessage] values. Use [codec.JsonCodec] or
// [codec.StrictJsonCodec]. The strict codec rejects duplicate keys throughout
// the document here and checks unknown struct fields when [Get] decodes a section.
// Read and decode errors are returned unchanged. A null root is an error.
func OpenWithContext(ctx context.Context, p provider.Provider, c codec.Codec) (*Document, error) {
	fields, err := LoadWithContext[map[string]json.RawMessage](ctx, p, c)
	if err != nil {
		return nil, err
	}
	if *fields == nil {
		return nil, errors.New("confstore: expected a JSON object, got null")
	}
	return &Document{fields: *fields, decoder: c}, nil
}

// Get decodes a section into a fresh T owned by the caller. Each argument
// names one case-sensitive object key. Dots are literal. Read an array as
// a slice. A missing key returns an error matching [ErrPathNotFound].
// A null leaf is present. For example, Get[*string] returns a non-nil
// result pointing to a nil *string for JSON null. Traversing a scalar,
// array or null to reach a child key fails without matching ErrPathNotFound.
// Decode errors wrap the original error. On failure the result is nil.
//
//	port, err := confstore.Get[int](doc, "db", "port")
func Get[T any](doc *Document, key string, rest ...string) (*T, error) {
	path := append([]string{key}, rest...)
	fields := doc.fields
	var raw json.RawMessage
	for i, name := range path {
		var ok bool
		raw, ok = fields[name]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrPathNotFound, path[:i+1])
		}
		if i == len(path)-1 {
			break
		}
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(raw, &nested); err != nil {
			return nil, fmt.Errorf("decode object %q: %w", path[:i+1], err)
		}
		if nested == nil {
			return nil, fmt.Errorf("confstore: expected a JSON object at %q, got null", path[:i+1])
		}
		fields = nested
	}
	// A custom UnmarshalJSON method can modify its input.
	var value T
	if err := doc.decoder.Unmarshal(bytes.Clone(raw), &value); err != nil {
		return nil, fmt.Errorf("decode %q: %w", path, err)
	}
	return &value, nil
}
