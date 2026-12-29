# confstore

Lightweight configuration loader for Go. Combine a `Provider` (file, HTTP, etc.) with a `Codec` (JSON by default) to load typed configs.

## Install

```
go get github.com/go-sphere/confstore
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/go-sphere/confstore"
    "github.com/go-sphere/confstore/codec"
    "github.com/go-sphere/confstore/provider/file"
)

type AppConf struct {
    Addr string `json:"addr"`
    Mode string `json:"mode"`
}

func main() {
    // Load from a local JSON file
    p := file.New("./config.json", file.WithTrimBOM())
    cfg, err := confstore.Load[AppConf](p, codec.JsonCodec())
    if err != nil { panic(err) }
    fmt.Printf("%+v\n", *cfg)
}
```

`Load` allocates a new value; use `Fill` to decode into a value you already own
(for example one carrying defaults). Both have `...WithContext` variants that
pass a `context.Context` to the provider:

```go
cfg := AppConf{Addr: "127.0.0.1:8080"} // defaults
if err := confstore.Fill(p, codec.JsonCodec(), &cfg); err != nil { panic(err) }

loaded, err := confstore.LoadWithContext[AppConf](ctx, p, codec.JsonCodec())
```

## Providers

- `provider/file` — load from filesystem or a custom `fs.FS`.
  - Options:
    - `file.WithFS(fsys fs.FS)`
    - `file.WithExpandEnv()` — expand env vars in the path
    - `file.WithTrimBOM()` — trim UTF-8 BOM

- `provider/http` — fetch from HTTP(S).
  - Options:
    - `http.WithTimeout(d time.Duration)` — client-level timeout for the internal client
    - `http.WithClient(c *http.Client)`
    - `http.WithMethod(m string)`
    - `http.WithHeader(key, value string)` / `http.WithHeaders(h http.Header)`
    - `http.WithMaxBodySize(n int64)` — limit response body size (bytes)

- `provider/reader` — read from an `io.Reader` (`reader.NewReader(r)`) or a fixed immutable byte slice (`reader.NewBytes(b)`).

- `provider.Select` / `provider.Selector` — select a provider dynamically from ordered cases (`provider.If`, `provider.IfE`), e.g. routing remote URLs (`http.IsRemoteURL`) vs local paths (`file.IsLocalPath`). `provider.ReaderFunc` adapts a plain function to `provider.Provider`.

### HTTP example

```go
import confhttp "github.com/go-sphere/confstore/provider/http"

srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
    w.Header().Set("Content-Type", "application/json")
    _, _ = w.Write([]byte(`{"addr":"0.0.0.0:8080","mode":"prod"}`))
}))
defer srv.Close()

p := confhttp.New(srv.URL,
    confhttp.WithHeader("Accept", "application/json"),
    confhttp.WithMaxBodySize(1<<20), // 1MB
)
cfg, err := confstore.Load[AppConf](p, codec.JsonCodec())
```

### Dynamic Selection example

```go
p := provider.NewSelect(path,
    provider.If(confhttp.IsRemoteURL, func(s string) provider.Provider { return confhttp.New(s) }),
    provider.If(file.IsLocalPath, func(s string) provider.Provider { return file.New(s) }),
)
```

## Merge JSON configuration

Use `provider.NewJSONMerge` to layer environment-specific settings over a base
file. It combines JSON before decoding into Go, so nested objects merge the
same way whether the destination uses structs or maps.

```go
p := provider.NewExpandEnv(provider.NewJSONMerge(
    file.New("config.json"),
    file.New("config.prod.json"),
))
cfg, err := confstore.Load[AppConf](p, codec.StrictJsonCodec())
```

For example, merging `{"db":{"host":"localhost","port":5432}}` with
`{"db":{"host":"db.internal"}}` keeps port 5432 and changes the host.
Objects merge recursively by case-sensitive key. Later arrays, scalars and
explicit `null` values replace earlier values in full. Numbers keep their
precision in the merged JSON.

Each source must contain one JSON value with no duplicate keys. Errors identify
the source by its zero-based index. In the example above, expansion runs after
merging, so only placeholders that survive the merge need values. Use quoted
placeholders like `"${HOST}"` to keep the input valid JSON. For an unquoted
number like `{"port":${PORT}}`, wrap that source with `NewExpandEnv` before
merging.

## Expand variables

Wrap any provider to expand environment variables inside the raw bytes (text configs):

```go
import (
    "github.com/go-sphere/confstore/provider"
    "github.com/go-sphere/confstore/provider/file"
)

wrapped := provider.NewExpandEnv(file.New("./config.json"))
```

Only `${NAME}` is replaced. Reading fails if a referenced variable is not set (an
empty value is fine), and any other `$` is kept as is, so passwords and hashes
need no escaping. `$NAME` and `${NAME:-default}` are not supported.

Use `provider.NewExpand` to supply a lookup with the same signature as
`os.LookupEnv`. Both adapters insert values verbatim, without JSON escaping
or a second round of expansion.

```go
values := map[string]string{"HOST": "db.internal"}
p := provider.NewExpand(file.New("config.json"), func(name string) (string, bool) {
    value, ok := values[name]
    return value, ok
})
```

## Codecs

- `codec.JsonCodec()` — JSON via `encoding/json`
- `codec.StrictJsonCodec()` — reject duplicate keys, unknown struct fields and trailing input. With `NewJSONMerge`, unknown fields are checked on the merged document.
- `codec.StringCodec()` — raw `string` / `*string` pass-through without parsing
- `codec.NewCodec(encoder, decoder)` — adapt custom marshal/unmarshal functions
- `codec.FallbackCodecGroup` — try multiple codecs in order (`codec.NewCodecGroup(...)`)

```go
group := codec.NewCodecGroup(codec.JsonCodec() /*, yamlCodec, tomlCodec, ...*/)
```

## Notes

- Errors from the HTTP provider include method and URL. Non-2xx statuses report the full status string.
- When `WithMaxBodySize` is set, bodies exceeding the limit return `http.ErrBodyTooLarge`.
- Prefer controlling request deadlines with `context.Context` (e.g., `context.WithTimeout`). By default the HTTP client has no timeout; if needed, `http.WithTimeout` configures a client-level timeout.
- `provider/http` honors cancellation and deadlines. `provider.Select` checks cancellation before selection and `provider.JSONMerge` checks it between reads. `provider/file` and `provider/reader` cannot cancel an in-flight read.

## License

**confstore** is released under the MIT license. [See LICENSE](LICENSE) for details.
