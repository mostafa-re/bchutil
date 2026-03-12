# bchutil

A drop-in replacement for [`github.com/cpacia/bchutil`](https://github.com/cpacia/bchutil) with updated dependencies and no deprecated modules.

Bitcoin Cash utility library for Go — provides BCH transaction signing, CashAddr/BitPay address encoding, and network constants on top of `btcsuite/btcd` without requiring a fork.

## Changes from the original

- **`btcec/v2`**: Migrated from deprecated `btcd/btcec` to `btcd/btcec/v2` with `ecdsa` sub-package.
- **`btcutil` path**: Updated from `github.com/btcsuite/btcutil` to `github.com/btcsuite/btcd/btcutil`.
- **No `ripemd160` import**: Removed dependency on deprecated `golang.org/x/crypto/ripemd160`; uses a local `Hash160Size` constant instead.

## Installation

```sh
go get github.com/mostafa-re/bchutil
```

## Migration

Replace the import path in your project:

```go
// before
import "github.com/cpacia/bchutil"

// after
import "github.com/mostafa-re/bchutil"
```

No API changes — all exported types, functions, and constants remain the same.

## Features

- BCH transaction signing (BIP143 sighash with fork ID)
- CashAddr encoding/decoding (P2PKH & P2SH)
- BitPay address format support
- Unified `PayToAddrScript` for all BCH address types
- BCH network magic bytes and service flags
- DNS seed lists for mainnet and testnet

## License

[MIT](LICENSE)
