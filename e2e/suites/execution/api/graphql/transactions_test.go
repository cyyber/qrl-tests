//go:build e2e

package graphql

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
)

// Aliases name fields as JSON-RPC does.
const (
	logFields = `logIndex: index account { address } topics data transaction { hash }`
	txFields  = `hash nonce transactionIndex: index from { address } to { address } value gas
		maxFeePerGas maxPriorityFeePerGas input: inputData type accessList { address storageKeys }
		descriptor extraParams publicKey signature raw block { number hash }
		status gasUsed cumulativeGasUsed effectiveGasPrice effectiveTip rawReceipt
		createdContract { address } logs { ` + logFields + ` }`
)

func (fixture *liveFixture) expectMinedTransactions(ctx ginkgo.SpecContext) {
	for name, mined := range map[string]*types.Receipt{
		"transfer":        fixture.receipt,
		"contract deploy": fixture.deployReceipt,
		"contract call":   fixture.storeReceipt,
		"reverted call":   fixture.revertReceipt,
	} {
		want := fixture.wantTx(ctx, mined.TxHash)
		data := fixture.query(ctx, `{
			transaction(hash: "%s") { %s }
			block(hash: "%s") { transactionAt(index: %d) { %[2]s } }
		}`, mined.TxHash.Hex(), txFields, mined.BlockHash.Hex(), mined.TransactionIndex)
		gomega.Expect(data["transaction"]).To(gomega.Equal(want), name)
		gomega.Expect(data["block"]).To(gomega.Equal(object{"transactionAt": want}), name)
	}
}

func (fixture *liveFixture) expectPendingTransaction(ctx ginkgo.SpecContext) {
	want := fixture.wantTx(ctx, fixture.pendingTx.Hash())
	data := fixture.query(ctx, `{
		transaction(hash: "%s") { %s }
		pending { transactionCount transactions { %[2]s } }
	}`, fixture.pendingTx.Hash().Hex(), txFields)
	gomega.Expect(data["transaction"]).To(gomega.Equal(want))

	pool := data["pending"].(object)
	gomega.Expect(pool["transactions"]).To(gomega.ContainElement(want))
	count := testsuite.MustSucceed(hexutil.DecodeUint64(pool["transactionCount"].(string)))
	gomega.Expect(pool["transactions"]).To(gomega.HaveLen(int(count)))
}

func (fixture *liveFixture) expectSenderAndRecipientAtBlock(ctx ginkgo.SpecContext) {
	blockNumber := fixture.receipt.BlockNumber.Uint64()
	data := fixture.query(ctx, `{ transaction(hash: "%s") {
		toBefore: to(block: %d) { balance }
		toAfter: to(block: %d) { balance }
		fromBefore: from(block: %[2]d) { transactionCount }
		fromAfter: from(block: %[3]d) { transactionCount }
	} }`, fixture.minedTx.Hash().Hex(), blockNumber-1, blockNumber)
	gomega.Expect(data["transaction"]).To(gomega.Equal(object{
		"toBefore":   object{"balance": "0x0"},
		"toAfter":    object{"balance": hexutil.EncodeBig(fixture.minedTx.Value())},
		"fromBefore": object{"transactionCount": hexutil.EncodeUint64(fixture.minedTx.Nonce())},
		"fromAfter":  object{"transactionCount": hexutil.EncodeUint64(fixture.minedTx.Nonce() + 1)},
	}))
}

// wantTx is a transaction and its receipt, if it has one, from JSON-RPC.
func (fixture *liveFixture) wantTx(ctx context.Context, hash common.Hash) object {
	ginkgo.GinkgoHelper()
	tx := call[object](ctx, fixture, "qrl_getTransactionByHash", hash)
	mined := call[object](ctx, fixture, "qrl_getTransactionReceipt", hash)

	want := object{
		"from":            account(tx["from"]),
		"to":              account(tx["to"]),
		"raw":             call[string](ctx, fixture, "qrl_getRawTransactionByHash", hash),
		"block":           nil,
		"effectiveTip":    nil,
		"rawReceipt":      "0x",
		"createdContract": account(mined["contractAddress"]),
		"logs":            nil,
	}
	for _, field := range []string{
		"hash", "nonce", "transactionIndex", "value", "gas", "maxFeePerGas", "maxPriorityFeePerGas", "input",
		"type", "accessList", "descriptor", "extraParams", "publicKey", "signature",
	} {
		want[field] = tx[field]
	}
	for _, field := range []string{"status", "gasUsed", "cumulativeGasUsed", "effectiveGasPrice"} {
		want[field] = mined[field]
	}
	if mined == nil {
		return want
	}

	blockHash := mined["blockHash"].(string)
	want["block"] = object{"number": mined["blockNumber"], "hash": blockHash}
	want["logs"] = wantLogs(mined["logs"].([]any))
	index := testsuite.MustSucceed(hexutil.DecodeUint64(mined["transactionIndex"].(string)))
	want["rawReceipt"] = call[[]string](ctx, fixture, "debug_getRawReceipts", blockHash)[index]

	header := testsuite.MustSucceed(fixture.node.Execution.HeaderByHash(ctx, common.HexToHash512(blockHash)))
	price := testsuite.MustSucceed(hexutil.DecodeBig(mined["effectiveGasPrice"].(string)))
	want["effectiveTip"] = hexutil.EncodeBig(new(big.Int).Sub(price, header.BaseFee))
	return want
}

// wantLogs are the GraphQL logs of JSON-RPC logs.
func wantLogs(logs []any) []any {
	want := make([]any, len(logs))
	for i, log := range logs {
		log := log.(object)
		want[i] = object{
			"logIndex":    log["logIndex"],
			"account":     account(log["address"]),
			"topics":      log["topics"],
			"data":        log["data"],
			"transaction": object{"hash": log["transactionHash"]},
		}
	}
	return want
}
