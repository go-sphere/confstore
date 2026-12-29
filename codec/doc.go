// Package codec converts configuration values to and from bytes for
// github.com/go-sphere/confstore.
//
// [Codec] combines [Encoder] and [Decoder]. Ready-made codecs:
//
//   - [JsonCodec] uses encoding/json.
//   - [StrictJsonCodec] also rejects duplicate keys and unknown struct fields.
//   - [StringCodec] copies bytes to and from a string without parsing.
//   - [NewCodec] builds a Codec from any marshal/unmarshal function pair,
//     for example yaml.Marshal and yaml.Unmarshal from a YAML library.
//   - [NewCodecGroup] tries several codecs in order and uses the first that
//     succeeds.
//
// # Usage
//
//	import "github.com/go-sphere/confstore/codec"
//
//	var cfg struct {
//		Addr string `json:"addr"`
//	}
//	c := codec.StrictJsonCodec()
//	if err := c.Unmarshal([]byte(`{"addr":":8080"}`), &cfg); err != nil {
//		return err
//	}
//
// Use [NewCodecGroup] when the format is unknown. Each decode attempt
// starts from a zero value and success replaces the destination. A later
// codec may accept data that a strict codec rejected.
//
// The built-in JSON and string codecs are safe to share. Custom codecs
// and groups are safe to share if their functions and members are.
package codec
