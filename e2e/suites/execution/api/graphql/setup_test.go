//go:build e2e

package graphql

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/live"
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

// What the suite put on chain before its specs.
var (
	node      *live.Node
	url       string
	sender    common.Address
	recipient = common.BytesToAddress([]byte("graphql e2e recipient"))
	emitter   common.Address

	minedTx       *types.Transaction
	receipt       *types.Receipt
	pendingTx     *types.Transaction
	deployReceipt *types.Receipt
	storeReceipt  *types.Receipt
	revertReceipt *types.Receipt
)

func sendPending(ctx context.Context, wallet qrlwallet.Wallet) {
	ginkgo.GinkgoHelper()
	// The base fee never drops below 7 planck, so no block includes it.
	pendingTx = testsuite.MustSucceed(types.SignNewTx(wallet, types.NewZondSigner(node.ChainID), &types.DynamicFeeTx{
		ChainID:    node.ChainID,
		Nonce:      0,
		GasTipCap:  big.NewInt(2),
		GasFeeCap:  big.NewInt(4),
		Gas:        params.TxGas + params.TxAccessListAddressGas + params.TxAccessListStorageKeyGas,
		To:         &recipient,
		Value:      big.NewInt(1),
		AccessList: types.AccessList{{Address: recipient, StorageKeys: []common.StorageKey{{1}}}},
	}))
	data := query(ctx, `mutation { sendRawTransaction(data: "%s") }`, encode(pendingTx))
	gomega.Expect(data["sendRawTransaction"]).To(gomega.Equal(pendingTx.Hash().Hex()))
}

// deployEmitter deploys EventEmitter, calls it and has a call to it revert.
func deployEmitter(ctx context.Context) {
	ginkgo.GinkgoHelper()
	auth := testsuite.MustSucceed(bind.NewKeyedTransactorWithChainID(node.Wallet, node.ChainID))
	auth.Context = ctx

	address, deployTx, binding, err := contracts.DeployEventEmitter(auth, node.Execution,
		big.NewInt(1), "graphql", []byte("deployed"), contracts.EventEmitterRecord{Amount: big.NewInt(2), Recipient: recipient}, []uint16{3})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	emitter = address
	deployReceipt = testsuite.MustSucceed(bind.WaitMined(ctx, node.Execution, deployTx))
	gomega.Expect(deployReceipt.Status).To(gomega.Equal(types.ReceiptStatusSuccessful))

	storeTx := testsuite.MustSucceed(binding.Store(auth, big.NewInt(6), big.NewInt(-7), [64]byte{8}, recipient, []byte("stored"), "note", true))
	// The gas of a call that reverts can't be estimated.
	auth.GasLimit = 1_000_000
	revertTx := testsuite.MustSucceed((&contracts.EventEmitterRaw{Contract: binding}).Transact(auth, "failReason"))

	storeReceipt = testsuite.MustSucceed(bind.WaitMined(ctx, node.Execution, storeTx))
	gomega.Expect(storeReceipt.Status).To(gomega.Equal(types.ReceiptStatusSuccessful))
	revertReceipt = testsuite.MustSucceed(bind.WaitMined(ctx, node.Execution, revertTx))
	gomega.Expect(revertReceipt.Status).To(gomega.Equal(types.ReceiptStatusFailed))
}
