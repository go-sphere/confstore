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
	data, err := e.provider.Read(ctx)
	if err != nil {
		return nil, err
	}
	var missing []string
	expanded := placeholder.ReplaceAllFunc(data, func(match []byte) []byte {
		name := string(bytes.TrimSuffix(bytes.TrimPrefix(match, []byte("${")), []byte("}")))
		value, ok := os.LookupEnv(name)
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
