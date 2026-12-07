package signing

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/theQRL/go-qrllib/wallet/common"
	walletmldsa "github.com/theQRL/go-qrllib/wallet/ml_dsa_87"
)

// The expected values were produced by qrysm's SSZ generated code and
// beacon-chain/core/signing for the same inputs.

func TestDepositRootsMatchQrysm(t *testing.T) {
	publicKey := bytes.Repeat([]byte{0x11}, PublicKeyLength)
	recipient := bytes.Repeat([]byte{0x22}, WithdrawalRecipientLength)
	commitment := bytes.Repeat([]byte{0x33}, RandaoCommitmentLength)
	signature := bytes.Repeat([]byte{0x44}, SignatureLength)

	message := DepositMessage{
		PublicKey: publicKey, WithdrawalRecipient: recipient, Amount: 40000000000000, RandaoCommitment: commitment,
	}
	messageRoot, err := message.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, "a4b8eccfe461dbc9bcda3524e9bf096aa7b4e245f7eb76cdddcc21a167bd6990", hex.EncodeToString(messageRoot[:]))

	dataRoot, err := DepositData{DepositMessage: message, Signature: signature}.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, "91e072b0c1af4f7bdd79634895eadf82ade8ef1e77e7b79d66dd448d0f340123", hex.EncodeToString(dataRoot[:]))
}

func TestDepositRootsRejectWrongLengths(t *testing.T) {
	_, err := DepositMessage{PublicKey: []byte{1}}.HashTreeRoot()
	require.ErrorContains(t, err, "deposit public key must be 2592 bytes")
}

func TestDepositDomainMatchesQrysm(t *testing.T) {
	domain := ComputeDomain(DomainDeposit, ForkVersion{0x10, 0x00, 0x00, 0x20}, Root{})
	require.Equal(t, "0300000014a245e19985c526271213b92ac915999e4bd92e4c4a3c05e19f7557", hex.EncodeToString(domain[:]))
}

func testSeed() common.Seed {
	var seed common.Seed
	for index := range seed {
		seed[index] = byte(0x91 + index)
	}
	return seed
}

func TestVerifyChecksMLDSASignatures(t *testing.T) {
	wallet, err := walletmldsa.NewWalletFromSeed(testSeed())
	require.NoError(t, err)
	publicKey := wallet.GetPK()

	message := Root{0x01}
	signature, err := wallet.Sign(message[:])
	require.NoError(t, err)
	require.NoError(t, Verify(message, publicKey[:], signature[:]))

	tampered := signature
	tampered[0] ^= 0xff
	require.EqualError(t, Verify(message, publicKey[:], tampered[:]), "signature did not verify")
	require.EqualError(t, Verify(Root{0x02}, publicKey[:], signature[:]), "signature did not verify")

	require.ErrorContains(t, Verify(message, publicKey[:], signature[:SignatureLength-1]), "signature must be 4627 bytes, got 4626")
	require.Error(t, Verify(message, publicKey[:PublicKeyLength-1], signature[:]))
}

func TestRandaoCommitmentMatchesQrysm(t *testing.T) {
	seed := testSeed()
	commitment := RandaoCommitment(seed[:])
	require.Equal(t, "17cf549cff2f5b83c8c68e8a07c3e09783c3a7bbcd9f3098499ac5df90dec9e376c1d2d29e242c0b3f126045f9b15451334ae7df732fc18b34e73dc610e5cb60", hex.EncodeToString(commitment[:]))
}
