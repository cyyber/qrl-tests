//go:build e2e

package graphql

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	"github.com/cyyber/qrl-tests/e2e/suites/execution/abi/contracts"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/accounts/abi/bind"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	qrlwallet "github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	"github.com/theQRL/go-qrl/params"
)

func (fixture *liveFixture) sendPending(ctx context.Context, wallet qrlwallet.Wallet) {
	ginkgo.GinkgoHelper()
	// The base fee never drops below 7 planck, so no block includes it.
	fixture.pendingTx = testsuite.MustSucceed(types.SignNewTx(wallet, types.NewZondSigner(fixture.node.ChainID), &types.DynamicFeeTx{
		ChainID:    fixture.node.ChainID,
		Nonce:      0,
		GasTipCap:  big.NewInt(2),
		GasFeeCap:  big.NewInt(4),
		Gas:        params.TxGas + params.TxAccessListAddressGas + params.TxAccessListStorageKeyGas,
		To:         &recipient,
		Value:      big.NewInt(1),
		AccessList: types.AccessList{{Address: recipient, StorageKeys: []common.StorageKey{{1}}}},
	}))
	data := fixture.query(ctx, `mutation { sendRawTransaction(data: "%s") }`, encode(fixture.pendingTx))
	gomega.Expect(data["sendRawTransaction"]).To(gomega.Equal(fixture.pendingTx.Hash().Hex()))
}

// deployEmitter deploys EventEmitter, calls it and has a call to it revert.
func (fixture *liveFixture) deployEmitter(ctx context.Context) {
	ginkgo.GinkgoHelper()
	auth := testsuite.MustSucceed(bind.NewKeyedTransactorWithChainID(fixture.node.Wallet, fixture.node.ChainID))
	auth.Context = ctx

	address, deployTx, binding, err := contracts.DeployEventEmitter(auth, fixture.node.Execution,
		big.NewInt(1), "graphql", []byte("deployed"), contracts.EventEmitterRecord{Amount: big.NewInt(2), Recipient: recipient}, []uint16{3})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	fixture.emitter = address
	fixture.deployReceipt = testsuite.MustSucceed(bind.WaitMined(ctx, fixture.node.Execution, deployTx))
	gomega.Expect(fixture.deployReceipt.Status).To(gomega.Equal(types.ReceiptStatusSuccessful))

	storeTx := testsuite.MustSucceed(binding.Store(auth, big.NewInt(6), big.NewInt(-7), [64]byte{8}, recipient, []byte("stored"), "note", true))
	// The gas of a call that reverts can't be estimated.
	auth.GasLimit = 1_000_000
	revertTx := testsuite.MustSucceed((&contracts.EventEmitterRaw{Contract: binding}).Transact(auth, "failReason"))

	fixture.storeReceipt = testsuite.MustSucceed(bind.WaitMined(ctx, fixture.node.Execution, storeTx))
	gomega.Expect(fixture.storeReceipt.Status).To(gomega.Equal(types.ReceiptStatusSuccessful))
	fixture.revertReceipt = testsuite.MustSucceed(bind.WaitMined(ctx, fixture.node.Execution, revertTx))
	gomega.Expect(fixture.revertReceipt.Status).To(gomega.Equal(types.ReceiptStatusFailed))
}
