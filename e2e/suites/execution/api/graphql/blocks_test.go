//go:build e2e

package graphql

import (
	"context"
	"math/big"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
)

// Aliases name fields as JSON-RPC does.
const blockFields = `number hash parent { hash } miner { address } stateRoot transactionsRoot receiptsRoot
	logsBloom extraData gasLimit gasUsed timestamp prevRandao: random baseFeePerGas nextBaseFeePerGas
	withdrawalsRoot withdrawals { index validatorIndex: validator address amount }
	transactionCount transactions { hash } rawHeader raw`

func expectLatestBlock(ctx ginkgo.SpecContext) {
	latest := testsuite.MustSucceed(node.Execution.BlockNumber(ctx))
	block := query(ctx, `{ block { number } }`)["block"].(object)
	gomega.Expect(hexutil.DecodeUint64(block["number"].(string))).To(gomega.BeNumerically(">=", latest))
}

func expectBlocksByNumberAndHash(ctx ginkgo.SpecContext) {
	for _, number := range []*big.Int{new(big.Int), receipt.BlockNumber} {
		expectBlock(ctx, number)
	}
}

func expectBlockWithWithdrawals(ctx ginkgo.SpecContext) {
	var number *big.Int
	next := big.NewInt(1)
	gomega.Eventually(func(g gomega.Gomega) {
		head, err := node.Execution.BlockNumber(ctx)
		g.Expect(err).NotTo(gomega.HaveOccurred())
		for ; number == nil && next.Uint64() <= head; next.Add(next, common.Big1) {
			block, err := node.Execution.BlockByNumber(ctx, next)
			g.Expect(err).NotTo(gomega.HaveOccurred())
			if len(block.Withdrawals()) > 0 {
				number = block.Number()
			}
		}
		g.Expect(number).NotTo(gomega.BeNil())
	}).WithContext(ctx).WithTimeout(4*time.Minute).WithPolling(time.Second).Should(gomega.Succeed(), "no block has withdrawals")
	expectBlock(ctx, number)
}

func expectBlockRange(ctx ginkgo.SpecContext) {
	last := receipt.BlockNumber.Uint64()
	var want []any
	for number := last - 1; number <= last; number++ {
		want = append(want, query(ctx, `{ block(number: %d) { number hash } }`, number)["block"])
	}
	gomega.Expect(query(ctx, `{ blocks(from: %d, to: %d) { number hash } }`, last-1, last)["blocks"]).To(gomega.Equal(want))

	// Without an end, the range ends at the latest block.
	latest := testsuite.MustSucceed(node.Execution.BlockNumber(ctx))
	open := query(ctx, `{ blocks(from: %d) { number hash } }`, last-1)["blocks"].([]any)
	gomega.Expect(len(open)).To(gomega.BeNumerically(">=", latest-last+2))
	gomega.Expect(open[:2]).To(gomega.Equal(want))
}

// expectBlock checks a block, by number and by hash, against JSON-RPC.
func expectBlock(ctx context.Context, number *big.Int) {
	ginkgo.GinkgoHelper()
	want := call[object](ctx, "qrl_getBlockByNumber", hexutil.EncodeBig(number), false)
	hash := want["hash"].(string)

	want["parent"] = nil
	if number.Sign() > 0 {
		want["parent"] = object{"hash": want["parentHash"]}
	}
	want["miner"] = account(want["miner"])
	hashes := want["transactions"].([]any)
	transactions := make([]any, len(hashes))
	for i, txHash := range hashes {
		transactions[i] = object{"hash": txHash}
	}
	want["transactions"] = transactions
	want["transactionCount"] = hexutil.EncodeUint64(uint64(len(hashes)))
	want["rawHeader"] = call[string](ctx, "debug_getRawHeader", hash)
	want["raw"] = call[string](ctx, "debug_getRawBlock", hash)
	fees := testsuite.MustSucceed(node.Execution.FeeHistory(ctx, 1, number, nil))
	want["nextBaseFeePerGas"] = hexutil.EncodeBig(fees.BaseFee[1])
	delete(want, "parentHash")
	delete(want, "size")

	data := query(ctx, `{
		byNumber: block(number: %d) { %s }
		byHash: block(hash: "%s") { %[2]s }
	}`, number, blockFields, hash)
	gomega.Expect(data["byNumber"]).To(gomega.Equal(want), "block %d by number", number)
	gomega.Expect(data["byHash"]).To(gomega.Equal(want), "block %d by hash", number)
}
