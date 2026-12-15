# Changelog

This project follows [semantic versioning](https://semver.org/).

## v0.1.0

First release.

- `Client` for every data operation an SSDiskDB server offers to remote
  clients: strings, counters, keys and expiry, hashes, lists, sets, sorted sets,
  bitmaps, distinct counts, geospatial sets, streams, JSON documents, `Atomic`
  and `Cas`. `Do` calls any operation by name.
- `ssdiskdb://` and `ssdiskdb+https://` addresses, or an HTTP(S) URL with
  `WithAPIKey` and `WithServerID`; `WithTimeout`, `WithTLSConfig`,
  `WithHTTPClient`.
- `GetAs[T]` and `Decode[T]` for typed values; `[]byte` stays bytes.
- Errors: `ErrNotFound`, `ErrAuthentication`, `ErrInvalidConfig`,
  `*OperationError`, `*ConnectionError` with `OutcomeUnknown` for writes whose
  result is unknown. Writes are never repeated automatically.
- Standard library only; Go 1.21 or newer.
