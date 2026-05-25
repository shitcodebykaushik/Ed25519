# Ed25519

This repository is an early Go implementation scaffold for Ed25519 cryptographic primitives.
The current commit establishes the project structure, core types, and the first package-level APIs that will be used for the full implementation.

## What has been achieved so far

- Created a Go module for the project: `github.com/shiiit/Ed25519`.
- Added the `field` package with a `FieldElement` type and placeholder arithmetic helpers.
- Added the `scalar` package with the scalar type and the group order constant `L`.
- Added the `curve` package with the `ExtendedPoint` structure used for curve-point arithmetic.
- Added the top-level `ed25519` package with key and signature size constants plus the `PrivateKey`, `PublicKey`, and `Signature` types.
- Confirmed the workspace builds successfully with `go build ./...`.

## Current project structure

```text
go.mod
curve/
  curve.go
ed25519/
  ed25519.go
field/
  field.go
scalar/
  scalar.go
```

## Package overview

### `field`

Defines the finite-field representation used by Ed25519:

- `FieldElement [5]uint64`
- `Add`
- `Sub`
- `Mul`
- `Square`
- `Invert`

At this stage, these functions are still stubs and return zero values.

### `scalar`

Defines scalar-related data:

- `Scalar [32]byte`
- `L`, the group order of the Ed25519 base point, stored in little-endian form.

### `curve`

Defines the point representation used for curve operations:

- `ExtendedPoint` with `X`, `Y`, `Z`, and `T` coordinates.
- `D`, the curve constant placeholder.

### `ed25519`

Defines the public-facing key and signature types:

- `PrivateKey`
- `PublicKey`
- `Signature`
- `PrivateKeySize = 32`
- `PublicKeySize = 32`
- `SignatureSize = 64`

## Status

The repository is now in a compilable baseline state, but the cryptographic implementation is not complete yet.
The remaining work is to implement the actual field arithmetic, curve arithmetic, scalar handling, and Ed25519 signing and verification logic.

## Build

```bash
go build ./...
```

## Next logical steps

1. Implement finite-field arithmetic in `field`.
2. Define curve constants and point operations in `curve`.
3. Add scalar reduction and scalar multiplication logic.
4. Implement key generation, signing, and verification in `ed25519`.