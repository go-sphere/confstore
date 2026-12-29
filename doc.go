// Package confstore loads typed configuration by combining a byte source
// with a decoder.
//
// A [github.com/go-sphere/confstore/provider.Provider] returns the raw
// configuration bytes (from a file, an HTTP endpoint, an io.Reader, or a fixed
// slice) and a [github.com/go-sphere/confstore/codec.Codec] decodes them. Use
// [Load] to allocate and return a new value of type T, or [Fill] to decode into
// a value the caller already owns, for example one pre-populated with
// defaults. [LoadWithContext] and [FillWithContext] pass a context to the
// provider for cancellation and deadlines.
//
// Use [Open] or [OpenWithContext] to read a JSON object once, then [Get]
// to decode each section into its own type.
//
// # Usage
//
//	import (
//		"github.com/go-sphere/confstore"
//		"github.com/go-sphere/confstore/codec"
//		"github.com/go-sphere/confstore/provider/file"
//	)
//
//	type AppConf struct {
//		Addr string `json:"addr"`
//		Mode string `json:"mode"`
//	}
//
//	p := file.New("./config.json", file.WithTrimBOM())
//	cfg, err := confstore.Load[AppConf](p, codec.JsonCodec())
//	if err != nil {
//		return err
//	}
//
// # Defaults and overrides
//
// Use [Fill] for one source and a struct with defaults. The codec determines
// how existing fields are updated. For multiple JSON sources, combine them
// with [github.com/go-sphere/confstore/provider.NewJSONMerge] before decoding.
// Later objects merge recursively and later arrays replace earlier arrays.
//
// # Reading sections
//
// [Open] reads a JSON object once. Each [Get] returns a fresh result. Pass
// separate keys to descend into objects. A dot inside a key stays literal.
// For a file containing {"db":{"port":5432}}, read the port as follows.
//
//	p := file.New("database.json")
//	doc, err := confstore.Open(p, codec.StrictJsonCodec())
//	if err != nil {
//		return err
//	}
//	port, err := confstore.Get[int](doc, "db", "port")
//
// With [github.com/go-sphere/confstore/codec.StrictJsonCodec], Open checks
// duplicate keys throughout the document. Get checks unknown struct fields
// in the selected section. Use Load with a root struct for a whole-file check.
//
// # Building blocks
//
//   - Package provider/file reads from disk or any io/fs.FS.
//   - Package provider/http fetches from an HTTP(S) endpoint.
//   - Package provider/reader reads from an io.Reader, fixed bytes, or a Go
//     value encoded once with NewStatic.
//   - Package provider combines sources with NewJSONMerge, expands variables
//     with NewExpandEnv or NewExpand, and selects a source at run time with
//     Selector or NewSelect.
//   - Package codec supplies JsonCodec, StrictJsonCodec, StringCodec,
//     NewCodec for custom formats, and NewCodecGroup to try several codecs in order.
//
// Load and Fill return provider and codec errors unchanged. Get wraps
// decoding errors with the path to the selected section.
package confstore
