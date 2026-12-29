# Changelog

## Unreleased

### Added

- `reader.NewStatic(value, encoder)` encodes a Go value once and returns a
  reusable in-memory provider for defaults and other fixed configuration.
- `confstore.Open` and `OpenWithContext` read a JSON object once. Use `Get[T]`
  to decode a section by key path. Missing keys match `ErrPathNotFound`.
- `codec.StrictJsonCodec()` rejects unknown struct fields, duplicate object keys
  and trailing input. `codec.JsonCodec()` keeps its existing behavior.
- `provider.NewJSONMerge` combines JSON sources in order before typed decoding.
  Objects merge recursively. Other values, including arrays and explicit nulls,
  replace earlier values. Each source must have unique object keys.
- `provider.NewExpand` accepts a custom `provider.LookupFunc` with the same
  placeholder rules as `provider.NewExpandEnv`.

### Breaking changes

- `provider.NewExpandEnv` replaces only `${NAME}` and fails when the variable is
  not set. The signature is unchanged, so the compiler does not point this out:

  | Configuration | Before | After |
  |---|---|---|
  | `${NAME}`, not set | empty string | `Read` returns an error naming the variable |
  | `${NAME}`, set to an empty value | empty string | empty string |
  | `$NAME` | expanded | kept as is; write `${NAME}` |
  | `$2a$10$...`, `pa$word`, `$$` | mangled | kept as is |

  `file.WithExpandEnv`, which expands the file path, is unchanged.

### Fixes

- Errors from `provider/http` name the URL without its user info, query and
  fragment. A failed load used to put the password or token of the configured
  URL into the error, and from there into the log.

## v0.0.6 (2026-11-19)

### Fixes

- `provider/http`: stop draining `resp.Body` when rejecting oversized responses (`WithMaxBodySize`), bound non-2xx connection-reuse draining to 4096 bytes with `io.CopyN`, and guard `WithMaxBodySize(math.MaxInt64)` against signed `int64` overflow in `io.LimitReader`.
- `codec`: clone the `codecs` slice in `NewCodecGroup` and guard against `nil` `Codec` elements in `FallbackCodecGroup.Marshal` and `FallbackCodecGroup.Unmarshal` so `nil` entries record an error and fall back instead of panicking.
- `provider`: fast-fail `(*Select).Read` when `ctx.Err() != nil` before running selector cases.
- `provider`: `Selector` now reports case errors joined with `ErrNoValidProvider` (via `SelectorWithErrors`).

### Documentation & Tooling

- Added package documentation and runnable examples across `confstore`, `codec`, `provider`, `provider/file`, `provider/http`, and `provider/reader`.
- Fixed `LoadWithContext[AppConf]` example and documented `provider/reader`, `provider.Select`, and `codec.StringCodec()` in `README.md`.
- Added `.gitattributes` and `CHANGELOG.md`.
