package validatorops

import (
	"encoding/hex"
	"testing"

	"github.com/cyyber/qrl-tests/e2e/internal/signing"
	"github.com/stretchr/testify/require"
)

func TestDeterministicKeyIsStable(t *testing.T) {
	first, err := DeterministicKey(0x91)
	require.NoError(t, err)
	second, err := DeterministicKey(0x91)
	require.NoError(t, err)
	other, err := DeterministicKey(0x92)
	require.NoError(t, err)

	require.Len(t, first.PublicKey(), signing.PublicKeyLength)
	require.Equal(t, first.PublicKey(), second.PublicKey())
	require.NotEqual(t, first.PublicKey(), other.PublicKey())
}

func TestRandaoCommitmentMatchesValidatorClient(t *testing.T) {
	// Marker 0x91 seeds the onion with 0x91, 0x92, ...; qrysm's crypto/randao
	// produces this commitment for that seed and its default layer count.
	key, err := DeterministicKey(0x91)
	require.NoError(t, err)
	require.Equal(t,
		"17cf549cff2f5b83c8c68e8a07c3e09783c3a7bbcd9f3098499ac5df90dec9e376c1d2d29e242c0b3f126045f9b15451334ae7df732fc18b34e73dc610e5cb60",
		hex.EncodeToString(key.RandaoCommitment()),
	)
}

func TestSignaturesVerify(t *testing.T) {
	key, err := DeterministicKey(0x91)
	require.NoError(t, err)

	var message signing.Root
	message[0] = 1
	signature, err := key.Sign(message[:])
	require.NoError(t, err)
	require.Len(t, signature, signing.SignatureLength)
	require.NoError(t, signing.Verify(message, key.PublicKey(), signature))

	message[0] = 2
	require.Error(t, signing.Verify(message, key.PublicKey(), signature))
}
