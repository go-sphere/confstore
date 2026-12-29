// Package jsonconfig checks JSON documents before decoding or merging them.
package jsonconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Validate requires a single JSON value with unique keys in each object.
func Validate(data []byte) error {
	// Token alone accepts streams and does not enforce the decoder's nesting limit.
	if !json.Valid(data) {
		// Recover the syntax error with its byte offset.
		return json.Unmarshal(data, new(json.RawMessage))
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return checkKeys(dec)
}

func checkKeys(dec *json.Decoder) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return nil
	}
	seen := make(map[string]bool)
	for dec.More() {
		if token == json.Delim('{') {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name := key.(string)
			if seen[name] {
				return fmt.Errorf("json: duplicate key %q at byte %d", name, dec.InputOffset())
			}
			seen[name] = true
		}
		if err := checkKeys(dec); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}
