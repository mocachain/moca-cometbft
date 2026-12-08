package types

import (
	"crypto/sha512"
	"encoding/binary"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/tmhash"
)

// RandaoContribution returns the bytes a proposer's randao reveal folds into
// RandaoMix: zeros for an empty reveal, the reveal itself when it is
// ed25519.SignatureSize bytes long, and otherwise, as for an ML-DSA-65
// proposer, the SHA-512 hash of the bytes the proposer signs.
func RandaoContribution(chainID string, height int64, reveal []byte) []byte {
	switch len(reveal) {
	case 0:
		return make([]byte, ed25519.SignatureSize)
	case ed25519.SignatureSize:
		return reveal
	default:
		sum := sha512.Sum512(randaoSignBytes(chainID, height))
		return sum[:]
	}
}

// randaoSignBytes returns the bytes a proposer signs as its randao reveal.
func randaoSignBytes(chainID string, height int64) []byte {
	heightBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(heightBytes, uint64(height))
	return append(tmhash.Sum([]byte(chainID+"/")), heightBytes...)
}
