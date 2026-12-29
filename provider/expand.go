package provider

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// placeholder matches ${NAME}, the only form [ExpandEnv] replaces.
var placeholder = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// LookupFunc returns the value for a name and whether it was found.
// An empty value with true counts as present, as in [os.LookupEnv].
type LookupFunc = func(string) (string, bool)

// ExpandEnv is a Provider adapter that expands environment variables
// present in the underlying provider's raw configuration bytes.
//
// It treats the configuration as UTF-8 text and replaces ${NAME} with the
// value of the environment variable NAME, which may be empty. Values are
// inserted as they are: they are not expanded again or escaped for the
// configuration format. Every other '$' is left alone, so passwords and hashes
// need no escaping, and neither $NAME nor ${NAME:-default} is supported.
type ExpandEnv struct {
	provider Provider
}

// NewExpandEnv wraps provider, which must be non-nil, and returns a
// [Provider] that expands environment variable placeholders in the bytes it
// returns. Variables are looked up on every Read, not at construction.
func NewExpandEnv(provider Provider) *ExpandEnv {
	return &ExpandEnv{provider: provider}
}

// Read implements Provider. It reads bytes from the wrapped provider and then
// expands the placeholders. It fails when a referenced variable is not set,
// naming every such variable. An error from the wrapped provider is returned
// unchanged.
func (e *ExpandEnv) Read(ctx context.Context) ([]byte, error) {
	return expand(ctx, e.provider, os.LookupEnv)
}

// NewExpand replaces ${NAME} in the source bytes using lookup. It follows
// the same rules as [ExpandEnv], including errors for missing names and
// verbatim insertion of values. Both arguments must be non-nil. Each Read
// calls lookup for each placeholder. Concurrent reads require a concurrency-safe
// source and lookup.
func NewExpand(source Provider, lookup LookupFunc) ReaderFunc {
	return func(ctx context.Context) ([]byte, error) {
		return expand(ctx, source, lookup)
	}
}

func expand(ctx context.Context, source Provider, lookup LookupFunc) ([]byte, error) {
	data, err := source.Read(ctx)
	if err != nil {
		return nil, err
	}
	var missing []string
	expanded := placeholder.ReplaceAllFunc(data, func(match []byte) []byte {
		name := string(bytes.TrimSuffix(bytes.TrimPrefix(match, []byte("${")), []byte("}")))
		value, ok := lookup(name)
		if !ok && !slices.Contains(missing, name) {
			missing = append(missing, name)
		}
		return []byte(value)
	})
	if len(missing) > 0 {
		return nil, fmt.Errorf("expand env: not set: %s", strings.Join(missing, ", "))
	}
	return expanded, nil
}
