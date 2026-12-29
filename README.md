# confstore

Load typed configuration in Go using only the standard library. A **provider**
reads bytes from a file, HTTP endpoint or memory. A **codec** turns those bytes
into a Go value. You choose both at the call site.

| What you need | Start with |
| --- | --- |
| Decode a complete configuration | `confstore.Load[T]` |
| Keep defaults in an existing struct | `confstore.Fill` |
| Combine defaults and overrides before decoding | `provider.NewJSONMerge` |
| Read a JSON object once and share it across components | `confstore.Open` and `confstore.Get[T]` |

## Install

Use Go 1.26.8 or later. To install the latest release, run
`go get github.com/go-sphere/confstore@latest`.

The examples below use APIs added after `v0.1.0-rc.1`. Until the next release,
install the development version in your Go module to run them.

```sh
go get github.com/go-sphere/confstore@master
```

See the [changelog](CHANGELOG.md) for upgrade notes.

## Load a JSON file

Save the following as `config.json`.

```json
{"addr":"127.0.0.1:8080","mode":"dev"}
```

Save this as `main.go` and run `go run .`. It prints `127.0.0.1:8080 dev`.

```go
package main

import (
	"fmt"
	"log"

	"github.com/go-sphere/confstore"
	"github.com/go-sphere/confstore/codec"
	"github.com/go-sphere/confstore/provider/file"
)

type AppConf struct {
	Addr string `json:"addr"`
	Mode string `json:"mode"`
}

func main() {
	p := file.New("config.json", file.WithTrimBOM())
	cfg, err := confstore.Load[AppConf](p, codec.StrictJsonCodec())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cfg.Addr, cfg.Mode)
}
```

Pass the value type as `T`. `Load[AppConf]` returns a new `*AppConf` on success
and a nil pointer on error. Both JSON codecs require a single JSON value.

| JSON behavior | `JsonCodec()` | `StrictJsonCodec()` |
| --- | --- | --- |
| Unknown field in a struct | Ignored | Error |
| Duplicate key in one object | Later values replace or merge with earlier ones | Error |
| Missing field | Keeps its current value | Keeps its current value |
| Second document or trailing garbage | Error | Error |

Strict decoding checks the shape of the data. Validate required values,
ranges and relationships between fields in your application. Custom
`UnmarshalJSON` methods handle their own unknown fields.

## Choose how to apply defaults

For one file, use `Fill` with a pointer to a struct. With `{"mode":"prod"}`
in the file, this prints `:8080 prod`.

```go
cfg := AppConf{Addr: ":8080", Mode: "dev"}
if err := confstore.Fill(file.New("config.json"), codec.JsonCodec(), &cfg); err != nil {
	return err
}
fmt.Println(cfg.Addr, cfg.Mode)
```

`Fill` delegates to the codec. A decoding error may leave the destination
partially updated. Repeated JSON decodes can also replace a whole map entry
when only one of its fields changed. Use a JSON merge for nested overrides.

### Layer Go defaults and files

Suppose a service has a default listening address, a base file with shared
settings and a production file that changes just the mode.

| Source, in read order | Content |
| --- | --- |
| Go defaults | `{"app":{"addr":":8080","mode":"dev"}}` |
| `base.json` | `{"app":{"addr":":${PORT}"},"db":{"port":5432}}` |
| `prod.json` | `{"app":{"mode":"prod"}}` |

Import `github.com/go-sphere/confstore/provider` and
`github.com/go-sphere/confstore/provider/reader` alongside the packages above.
Set `PORT=9090`. The following function returns an application configuration
with address `:9090` and mode `prod`.

```go
func loadApp() (*AppConf, error) {
	base := map[string]AppConf{"app": {Addr: ":8080", Mode: "dev"}}
	defaults, err := reader.NewStatic(base, codec.JsonCodec())
	if err != nil {
		return nil, err
	}
	merged := provider.NewJSONMerge(defaults, file.New("base.json"), file.New("prod.json"))
	doc, err := confstore.Open(provider.NewExpandEnv(merged), codec.StrictJsonCodec())
	if err != nil {
		return nil, err
	}
	return confstore.Get[AppConf](doc, "app")
}
```

`NewStatic` encodes once and copies the bytes. Changes to the original Go
value cannot affect later reads. Keep required secrets out of defaults so a
missing setting can still fail application validation.

`NewJSONMerge` reads every source in order and stops at the first error.
Each source must contain a single JSON value with unique object keys.
A source error includes its zero-based index, so `source[1]` above refers to
`base.json`.

- Two objects merge recursively. Missing keys keep their earlier values.
- In all other cases the later value wins. Arrays replace the entire array.
  Values such as `false`, `0`, `""` and `null` all override earlier values.
- Merge keys are case-sensitive. Use matching JSON tags on Go defaults.
  Numbers retain their precision in the merged JSON.

### Decide when to expand variables

| Input | Wrap | Effect |
| --- | --- | --- |
| `{"addr":":${PORT}"}` | `provider.NewExpandEnv(merged)` | Only placeholders that survive the merge need values. |
| `{"port":${PORT}}` | `provider.NewExpandEnv(file.New("base.json"))` inside the merge | With `PORT=9090`, the parser receives the number `9090`. |

`NewExpandEnv` looks up `${NAME}` on every read. An unset variable fails the
read and the error lists all missing names. An empty value counts as set.
`$NAME`, `$$` and `${NAME:-default}` stay literal. Values are inserted verbatim
without a second expansion. Quotes, backslashes and newlines in a value can
change or invalidate JSON. For arbitrary strings, encode them with `NewStatic`
and a JSON codec. To preserve literal placeholders in those strings, expand
only the other sources before merging.

For a custom lookup, pass a function with the signature of `os.LookupEnv`.

```go
values := map[string]string{"PORT": "9090"}
p := provider.NewExpand(file.New("base.json"), func(name string) (string, bool) {
	value, ok := values[name]
	return value, ok
})
```

## Read sections from a snapshot

`Open` reads the provider once and requires a JSON object at the root.
Each `Get` decodes an independent value. Reopen the provider to see changes.
Given `{"db":{"port":5432,"replica":null},"db.port":42}`, the lookups differ
as follows.

| Call | Result |
| --- | --- |
| `Get[int](doc, "db", "port")` | Pointer to `5432` |
| `Get[int](doc, "db.port")` | Pointer to `42` because the dot is literal |
| `Get[*string](doc, "db", "replica")` | Success with `*result == nil` |
| `Get[string](doc, "db", "host")` | Error matching `confstore.ErrPathNotFound` |
| `Get[int](doc, "db", "port", "child")` | Error because a number has no object keys |

Pass one case-sensitive key per argument. Read arrays into slices. To apply
a default only when a key is absent, use `errors.Is`.

```go
func databaseHost(doc *confstore.Document) (string, error) {
	host, err := confstore.Get[string](doc, "db", "host")
	if errors.Is(err, confstore.ErrPathNotFound) {
		return "localhost", nil
	}
	if err != nil {
		return "", err
	}
	return *host, nil
}
```

With `StrictJsonCodec`, `Open` checks duplicate keys throughout the document.
`Get[AppConf](doc, "app")` checks unknown fields only within `app`. To check
all sections together, use `Load` with a struct for the entire document.

## Choose a provider

| Source | Constructor | What happens on each read |
| --- | --- | --- |
| Local file | `file.New(path)` | Reads the file again. `WithFS` accepts an `fs.FS`, `WithTrimBOM` strips a UTF-8 BOM and `WithExpandEnv` expands the path. |
| HTTP or HTTPS | `confhttp.New(url)` | Makes a fresh request and accepts only 2xx responses. |
| Stream | `reader.NewReader(r)` | Consumes the remaining bytes. The caller closes the stream. |
| Fixed bytes | `reader.NewBytes(data)` | Returns a fresh copy. |
| Go value | `reader.NewStatic(value, encoder)` | Returns a copy of the bytes encoded at construction. |
| Custom function | `provider.ReaderFunc(fn)` | Calls `fn(ctx)`. |

### Set an HTTP deadline and body limit

Import `github.com/go-sphere/confstore/provider/http` as `confhttp`. By default,
the client has no timeout or response size limit.

```go
func loadRemote(ctx context.Context, url string) (*AppConf, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	p := confhttp.New(url,
		confhttp.WithHeader("Accept", "application/json"),
		confhttp.WithMaxBodySize(1<<20),
	)
	return confstore.LoadWithContext[AppConf](ctx, p, codec.StrictJsonCodec())
}
```

Test oversized responses with `errors.Is(err, confhttp.ErrBodyTooLarge)`.
`WithClient` takes precedence over `WithTimeout`. `WithMethod` changes the
default GET method. `WithHeader` replaces values for a header and
`WithHeaders` appends them.

`LoadWithContext`, `FillWithContext` and `OpenWithContext` pass the context to
the provider. HTTP requests honor cancellation. File and reader providers
cannot interrupt an in-flight read.

### Select a source at run time

`NewSelect` picks a provider again on each read. A read error from the
selected provider is returned immediately. Use `Selector` to choose once.

```go
p := provider.NewSelect(path,
	provider.If(confhttp.IsRemoteURL, func(s string) provider.Provider { return confhttp.New(s) }),
	provider.If(file.IsLocalPath, func(s string) provider.Provider { return file.New(s) }),
)
```

Use `provider.IfE` when constructing a provider can fail. If no case yields a
provider, the error matches `provider.ErrNoValidProvider`.

## Other formats

`Load` and `Fill` accept any `codec.Codec`. Use `codec.StringCodec()` for plain
text or `codec.NewCodec(marshal, unmarshal)` to adapt another format.

`codec.NewCodecGroup` tries codecs in order. Each attempt starts with a zero
value. Success replaces the destination, including any defaults passed to
`Fill`. A permissive fallback can accept input that a strict codec rejected.
Use the strict codec alone when validation is required.

## License

**confstore** is released under the MIT license. [See LICENSE](LICENSE) for details.
