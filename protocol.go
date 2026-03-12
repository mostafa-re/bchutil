package bchutil

import "github.com/btcsuite/btcd/wire"

// SFNodeBitcoinCash is the service bit used to identify Bitcoin Cash nodes.
const SFNodeBitcoinCash wire.ServiceFlag = 1 << 5

const (
	MainnetMagic wire.BitcoinNet = 0xe8f3e1e3
	TestnetMagic wire.BitcoinNet = 0xf4f3e5f4
	Regtestmagic wire.BitcoinNet = 0xfabfb5da
)
