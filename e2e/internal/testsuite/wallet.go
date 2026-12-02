package testsuite

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/accounts/abi/bind"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	qrlwallet "github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	"github.com/theQRL/go-qrl/params"
)

// NewFundedWallet creates a wallet and sends it one quanta from the shared
// wallet. It returns the mined transaction and its receipt too.
func NewFundedWallet(ctx context.Context, node *live.Node) (qrlwallet.Wallet, *types.Transaction, *types.Receipt) {
	ginkgo.GinkgoHelper()
	wallet := MustSucceed(qrlwallet.Generate(qrlwallet.ML_DSA_87))
	address := common.Address(wallet.GetAddress())

	nonce := MustSucceed(node.Execution.PendingNonceAt(ctx, node.Address))
	head := MustSucceed(node.Execution.HeaderByNumber(ctx, nil))
	tip := MustSucceed(node.Execution.SuggestGasTipCap(ctx))
	// Room for the base fee to double.
	feeCap := new(big.Int).Add(new(big.Int).Mul(head.BaseFee, big.NewInt(2)), tip)

	tx := MustSucceed(types.SignNewTx(node.Wallet, types.NewZondSigner(node.ChainID), &types.DynamicFeeTx{
		ChainID:   node.ChainID,
		Nonce:     nonce,
		GasTipCap: tip,
		GasFeeCap: feeCap,
		Gas:       params.TxGas,
		To:        &address,
		Value:     big.NewInt(params.Quanta),
	}))
	gomega.Expect(node.Execution.SendTransaction(ctx, tx)).To(gomega.Succeed())

	receipt := MustSucceed(bind.WaitMined(ctx, node.Execution, tx))
	gomega.Expect(receipt.Status).To(gomega.Equal(types.ReceiptStatusSuccessful))
	return wallet, tx, receipt
}
