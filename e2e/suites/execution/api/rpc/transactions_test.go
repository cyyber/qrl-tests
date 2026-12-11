//go:build e2e

package rpc

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	qrl "github.com/theQRL/go-qrl"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
	qrlwallet "github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	"github.com/theQRL/go-qrl/params"
	gorpc "github.com/theQRL/go-qrl/rpc"
)

// Transaction fields the API always returns, mined or pending.
var transactionFields = []string{"type", "chainId", "nonce", "gas", "maxFeePerGas", "maxPriorityFeePerGas", "accessList", "value", "input"}

// Fees of a transaction that stays in the pool, in planck. The base fee never
// drops below 7, so no block includes it.
var (
	pendingFeeCap = big.NewInt(4)
	pendingTip    = big.NewInt(2)
)

// Fields of a transaction's place in a block, which a pending one has null.
var blockPositionFields = []string{"blockHash", "blockNumber", "transactionIndex"}

func (tag blockTag) ref() gorpc.BlockNumberOrHash {
	if tag.hash != nil {
		return gorpc.BlockNumberOrHashWithHash(tag.hash(), false)
	}
	return gorpc.BlockNumberOrHashWithNumber(gorpc.BlockNumber(tag.number().Int64()))
}

func (fixture *liveFixture) expectBlockTransactions(ctx context.Context, tag blockTag) {
	method := "qrl_getBlockByNumber"
	if tag.hash != nil {
		method = "qrl_getBlockByHash"
	}
	raw := callObject(ctx, fixture.node, method, tag.arg(), true)
	for _, tx := range raw["transactions"].([]any) {
		testsuite.ExpectFields(tx.(testsuite.JSONObject), transactionFields...)
	}
}

// Receipts are only served for blocks in the database, so not the pending one.
func (fixture *liveFixture) expectBlockReceipts(ctx context.Context, tag blockTag) {
	receipts := testsuite.MustSucceed(fixture.node.Execution.BlockReceipts(ctx, tag.ref()))
	for _, receipt := range receipts {
		gomega.Expect(receipt.Type).To(gomega.Equal(uint8(types.DynamicFeeTxType)))
		gomega.Expect(receipt.EffectiveGasPrice).NotTo(gomega.BeNil())
	}
	for _, receipt := range testsuite.Call[[]testsuite.JSONObject](ctx, fixture.node, "qrl_getBlockReceipts", tag.arg()) {
		testsuite.ExpectFields(receipt, "type", "status", "effectiveGasPrice", "blockHash", "blockNumber")
	}
}

func (fixture *liveFixture) expectTransactionCount(ctx context.Context) {
	client, receipt := fixture.node.Execution, fixture.receipt
	block := testsuite.MustSucceed(client.BlockByHash(ctx, receipt.BlockHash))
	gomega.Expect(block.Transactions()).NotTo(gomega.BeEmpty())
	count := uint(len(block.Transactions()))
	gomega.Expect(client.TransactionCount(ctx, receipt.BlockHash)).To(gomega.Equal(count))

	byNumber := testsuite.Call[*hexutil.Uint](ctx, fixture.node, "qrl_getBlockTransactionCountByNumber", hexutil.EncodeBig(receipt.BlockNumber))
	gomega.Expect(byNumber).To(gomega.HaveValue(gomega.BeEquivalentTo(count)))
}

func (fixture *liveFixture) expectNoTransactionCount(ctx context.Context) {
	client := fixture.node.Execution
	_, err := client.TransactionCount(ctx, common.BytesToHash512([]byte("rpc e2e unknown block")))
	gomega.Expect(err).To(gomega.MatchError(qrl.NotFound))

	past := testsuite.MustSucceed(client.BlockNumber(ctx)) + 1_000_000
	gomega.Expect(testsuite.Call[*hexutil.Uint](ctx, fixture.node, "qrl_getBlockTransactionCountByNumber", hexutil.EncodeUint64(past))).To(gomega.BeNil())
}

func (fixture *liveFixture) sendPendingTransaction(ctx context.Context, wallet qrlwallet.Wallet) {
	ginkgo.GinkgoHelper()
	fixture.sender = common.Address(wallet.GetAddress())
	fixture.pending = testsuite.MustSucceed(types.SignNewTx(wallet, types.NewZondSigner(fixture.node.ChainID), &types.DynamicFeeTx{
		ChainID:   fixture.node.ChainID,
		Nonce:     0,
		GasTipCap: pendingTip,
		GasFeeCap: pendingFeeCap,
		Gas:       params.TxGas,
		To:        &recipient,
		Value:     big.NewInt(1),
	}))
	gomega.Expect(fixture.node.Execution.SendTransaction(ctx, fixture.pending)).To(gomega.Succeed())
}

func (fixture *liveFixture) expectMinedTransaction(ctx context.Context) {
	client, mined, receipt := fixture.node.Execution, fixture.mined, fixture.receipt
	tx, isPending, err := client.TransactionByHash(ctx, mined.Hash())
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(isPending).To(gomega.BeFalse())
	gomega.Expect(tx.Hash()).To(gomega.Equal(mined.Hash()))
	gomega.Expect(tx.AccessList()).NotTo(gomega.BeNil())
	gomega.Expect(tx.ChainId()).To(gomega.Equal(fixture.node.ChainID))

	index := receipt.TransactionIndex
	inBlock := testsuite.MustSucceed(client.TransactionInBlock(ctx, receipt.BlockHash, index))
	gomega.Expect(inBlock.Hash()).To(gomega.Equal(mined.Hash()))

	gomega.Expect(receipt.Type).To(gomega.Equal(uint8(types.DynamicFeeTxType)))
	gomega.Expect(receipt.Status).To(gomega.Equal(types.ReceiptStatusSuccessful))
	hashes := callObject(ctx, fixture.node, "qrl_getBlockByHash", receipt.BlockHash, false)["transactions"]
	gomega.Expect(hashes).To(gomega.ContainElement(mined.Hash().Hex()))
	block := testsuite.MustSucceed(client.BlockByHash(ctx, receipt.BlockHash))
	wantPrice := new(big.Int).Add(mined.GasTipCap(), block.BaseFee())
	if wantPrice.Cmp(mined.GasFeeCap()) > 0 {
		wantPrice = mined.GasFeeCap()
	}
	gomega.Expect(receipt.EffectiveGasPrice).To(gomega.Equal(wantPrice))

	for _, raw := range []testsuite.JSONObject{
		callObject(ctx, fixture.node, "qrl_getTransactionByHash", mined.Hash()),
		callObject(ctx, fixture.node, "qrl_getTransactionByBlockHashAndIndex", receipt.BlockHash, hexutil.Uint(index)),
		callObject(ctx, fixture.node, "qrl_getTransactionByBlockNumberAndIndex", hexutil.EncodeBig(receipt.BlockNumber), hexutil.Uint(index)),
	} {
		testsuite.ExpectFields(raw, transactionFields...)
		testsuite.ExpectFields(raw, "hash", "gasPrice")
		testsuite.ExpectFields(raw, blockPositionFields...)
		gomega.Expect(raw).To(gomega.HaveKeyWithValue("gasPrice", hexutil.EncodeBig(wantPrice)))
	}
	testsuite.ExpectFields(callObject(ctx, fixture.node, "qrl_getTransactionReceipt", mined.Hash()), "type", "status", "effectiveGasPrice")
}

func (fixture *liveFixture) expectPendingTransaction(ctx context.Context) {
	client, pending := fixture.node.Execution, fixture.pending
	tx, isPending, err := client.TransactionByHash(ctx, pending.Hash())
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(isPending).To(gomega.BeTrue())
	gomega.Expect(tx.Hash()).To(gomega.Equal(pending.Hash()))
	gomega.Expect(tx.AccessList()).NotTo(gomega.BeNil())

	_, err = client.TransactionReceipt(ctx, pending.Hash())
	gomega.Expect(err).To(gomega.MatchError(qrl.NotFound))

	raw := callObject(ctx, fixture.node, "qrl_getTransactionByHash", pending.Hash())
	testsuite.ExpectFields(raw, transactionFields...)
	gomega.Expect(raw).To(gomega.HaveKeyWithValue("gasPrice", hexutil.EncodeBig(pendingFeeCap)))
	testsuite.ExpectNullFields(raw, blockPositionFields...)
}

func (fixture *liveFixture) nodeAccount(ctx context.Context) common.Address {
	ginkgo.GinkgoHelper()
	managed := testsuite.Call[[]common.Address](ctx, fixture.node, "qrl_accounts")
	gomega.Expect(managed).NotTo(gomega.BeEmpty(), "the node manages no account")
	return managed[0]
}

// sendFromAccount has the node send one planck from its account, which clef
// signs, to the recipient.
func (fixture *liveFixture) sendFromAccount(ctx context.Context) (*types.Transaction, error) {
	var hash common.Hash512
	transfer := testsuite.JSONObject{"from": fixture.account, "to": recipient, "value": "0x1"}
	if err := fixture.node.Execution.Client().CallContext(ctx, &hash, "qrl_sendTransaction", transfer); err != nil {
		return nil, err
	}
	tx, _, err := fixture.node.Execution.TransactionByHash(ctx, hash)
	return tx, err
}

// expectNodePendingTransaction reads the pending transactions of the node's
// accounts while the pool has a transfer the node sent from its account. They
// leave out the pool's transaction of another account.
func (fixture *liveFixture) expectNodePendingTransaction(ctx context.Context) {
	var listed testsuite.JSONObject
	fixture.whilePending(ctx, func() (*types.Transaction, error) { return fixture.sendFromAccount(ctx) }, func(g gomega.Gomega, sent *types.Transaction) {
		var transactions []testsuite.JSONObject
		g.Expect(fixture.node.Execution.Client().CallContext(ctx, &transactions, "qrl_pendingTransactions")).To(gomega.Succeed())
		listed = nil
		for _, tx := range transactions {
			g.Expect(tx["hash"]).NotTo(gomega.Equal(fixture.pending.Hash().Hex()), "a transaction of another account")
			if tx["hash"] == sent.Hash().Hex() {
				listed = tx
			}
		}
		g.Expect(listed).NotTo(gomega.BeNil(), "the pending transactions do not have transaction %s", sent.Hash())
	})

	testsuite.ExpectFields(listed, transactionFields...)
	gomega.Expect(listed).To(gomega.HaveKeyWithValue("from", fixture.account.Hex()))
	testsuite.ExpectNullFields(listed, blockPositionFields...)
}
