package types

import (
	"crypto/sha512"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	cmtrand "github.com/cometbft/cometbft/libs/rand"
)

func TestRandaoContribution(t *testing.T) {
	const chainID = "randao-chain"
	require.Equal(t, make([]byte, ed25519.SignatureSize), RandaoContribution(chainID, 7, nil))

	reveal := cmtrand.Bytes(ed25519.SignatureSize)
	require.Equal(t, reveal, RandaoContribution(chainID, 7, reveal))

	// A longer reveal contributes the hash of the sign bytes, whatever its content.
	sum := sha512.Sum512(randaoSignBytes(chainID, 7))
	require.Equal(t, sum[:], RandaoContribution(chainID, 7, cmtrand.Bytes(mldsa65.SignatureSize)))
	require.Equal(t, sum[:], RandaoContribution(chainID, 7, cmtrand.Bytes(mldsa65.SignatureSize)))
	require.NotEqual(t, sum[:], RandaoContribution(chainID, 8, cmtrand.Bytes(mldsa65.SignatureSize)))
}

func TestVerifyRandaoMlDsa65Proposer(t *testing.T) {
	const chainID = "randao-chain"
	height := int64(7)
	lastMix := cmtrand.Bytes(ed25519.SignatureSize)
	mixOf := func(contribution []byte) []byte {
		mix := make([]byte, ed25519.SignatureSize)
		for i := range mix {
			mix[i] = lastMix[i] ^ contribution[i]
		}
		return mix
	}

	mlPriv, err := mldsa65.GenPrivKey()
	require.NoError(t, err)
	mlVal := NewValidator(mlPriv.PubKey(), 10)
	mlVals := NewValidatorSet([]*Validator{mlVal})
	mlReveal, err := mlPriv.Sign(randaoSignBytes(chainID, height))
	require.NoError(t, err)

	require.NoError(t, mlVals.VerifyRandao(chainID, lastMix, height, mlVal.Address,
		mixOf(RandaoContribution(chainID, height, mlReveal))))
	// The first 64 bytes of the signature are rejected, as is another height's value.
	require.Error(t, mlVals.VerifyRandao(chainID, lastMix, height, mlVal.Address,
		mixOf(mlReveal[:ed25519.SignatureSize])))
	require.Error(t, mlVals.VerifyRandao(chainID, lastMix, height, mlVal.Address,
		mixOf(RandaoContribution(chainID, height+1, mlReveal))))

	edPriv := ed25519.GenPrivKey()
	edVal := NewValidator(edPriv.PubKey(), 10)
	edVals := NewValidatorSet([]*Validator{edVal})
	edReveal, err := edPriv.Sign(randaoSignBytes(chainID, height))
	require.NoError(t, err)
	require.NoError(t, edVals.VerifyRandao(chainID, lastMix, height, edVal.Address, mixOf(edReveal)))
	// An ed25519 proposer must reveal its signature, not the hash.
	sum := sha512.Sum512(randaoSignBytes(chainID, height))
	require.Error(t, edVals.VerifyRandao(chainID, lastMix, height, edVal.Address, mixOf(sum[:])))
}
