package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/go-sphere/confstore/internal/jsonconfig"
)

// JSONMerge combines JSON sources in order. It is safe for concurrent reads
// if all sources are. Reading the zero value returns an error.
type JSONMerge struct {
	sources []Provider
}

// NewJSONMerge copies the source list and returns a [JSONMerge]. Each source
// must supply one JSON value with unique keys in each object. Matching objects
// merge recursively by case-sensitive key. In all other cases the later value
// replaces the earlier one, including arrays and explicit nulls.
// Numbers retain their original precision.
//
// Wrap the merge with [NewExpandEnv] to expand only the surviving
// placeholders. If a source needs expansion to become valid JSON, wrap
// that source before passing it to NewJSONMerge.
func NewJSONMerge(sources ...Provider) *JSONMerge {
	return &JSONMerge{sources: slices.Clone(sources)}
}

// Read reads each source anew with ctx, checking cancellation between reads.
// It returns JSON bytes or an error with no partial result. Source errors
// include the zero-based source index and wrap the original error.
// An empty list or a nil source is an error.
func (m *JSONMerge) Read(ctx context.Context) ([]byte, error) {
	if len(m.sources) == 0 {
		return nil, errors.New("merge JSON: no sources")
	}
	var result any
	for i, source := range m.sources {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if source == nil {
			return nil, fmt.Errorf("merge JSON source[%d]: %w", i, ErrNilProvider)
		}
		data, err := source.Read(ctx)
		if err != nil {
			return nil, fmt.Errorf("merge JSON source[%d]: %w", i, err)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := jsonconfig.Validate(data); err != nil {
			return nil, fmt.Errorf("merge JSON source[%d]: %w", i, err)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		var next any
		if err := dec.Decode(&next); err != nil {
			return nil, fmt.Errorf("merge JSON source[%d]: %w", i, err)
		}
		result = mergeJSON(result, next)
	}
	return json.Marshal(result)
}

func mergeJSON(base, override any) any {
	dst, ok := base.(map[string]any)
	src, merge := override.(map[string]any)
	if !ok || !merge {
		return override
	}
	for key, value := range src {
		dst[key] = mergeJSON(dst[key], value)
	}
	return dst
}
