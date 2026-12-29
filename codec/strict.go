package codec

import (
	"bytes"
	"encoding/json"

	"github.com/go-sphere/confstore/internal/jsonconfig"
)

// StrictJsonCodec uses [json.Marshal] and decodes a single JSON value.
// It rejects duplicate object keys and enables [json.Decoder.DisallowUnknownFields]
// for struct targets. Keys are compared after unescaping, with case preserved.
// Custom UnmarshalJSON methods control their own field checks.
//
// As with [JsonCodec], use a non-nil pointer. Absent fields retain their
// defaults and a decoding error may leave the target partially updated.
func StrictJsonCodec() Codec {
	return NewCodec(json.Marshal, func(data []byte, val any) error {
		if err := jsonconfig.Validate(data); err != nil {
			return err
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		return dec.Decode(val)
	})
}
