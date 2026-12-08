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

func (fixture *liveFixture) expectLatestBlock(ctx ginkgo.SpecContext) {
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	block := fixture.query(ctx, `{ block { number } }`)["block"].(object)
	gomega.Expect(hexutil.DecodeUint64(block["number"].(string))).To(gomega.BeNumerically(">=", latest))
}

func (fixture *liveFixture) expectBlocksByNumberAndHash(ctx ginkgo.SpecContext) {
	for _, number := range []*big.Int{new(big.Int), fixture.receipt.BlockNumber} {
		fixture.expectBlock(ctx, number)
	}
}

func (fixture *liveFixture) expectBlockWithWithdrawals(ctx ginkgo.SpecContext) {
	var number *big.Int
	next := big.NewInt(1)
	gomega.Eventually(func(g gomega.Gomega) {
		head, err := fixture.node.Execution.BlockNumber(ctx)
		g.Expect(err).NotTo(gomega.HaveOccurred())
		for ; number == nil && next.Uint64() <= head; next.Add(next, common.Big1) {
			block, err := fixture.node.Execution.BlockByNumber(ctx, next)
			g.Expect(err).NotTo(gomega.HaveOccurred())
			if len(block.Withdrawals()) > 0 {
				number = block.Number()
			}
		}
		g.Expect(number).NotTo(gomega.BeNil())
	}).WithContext(ctx).WithTimeout(4*time.Minute).WithPolling(time.Second).Should(gomega.Succeed(), "no block has withdrawals")
	fixture.expectBlock(ctx, number)
}

func (fixture *liveFixture) expectBlockRange(ctx ginkgo.SpecContext) {
	last := fixture.receipt.BlockNumber.Uint64()
	var want []any
	for number := last - 1; number <= last; number++ {
		want = append(want, fixture.query(ctx, `{ block(number: %d) { number hash } }`, number)["block"])
	}
	gomega.Expect(fixture.query(ctx, `{ blocks(from: %d, to: %d) { number hash } }`, last-1, last)["blocks"]).To(gomega.Equal(want))

	// Without an end, the range ends at the latest block.
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	open := fixture.query(ctx, `{ blocks(from: %d) { number hash } }`, last-1)["blocks"].([]any)
	gomega.Expect(len(open)).To(gomega.BeNumerically(">=", latest-last+2))
	gomega.Expect(open[:2]).To(gomega.Equal(want))
}

// expectBlock checks a block, by number and by hash, against JSON-RPC.
func (fixture *liveFixture) expectBlock(ctx context.Context, number *big.Int) {
	ginkgo.GinkgoHelper()
	want := call[object](ctx, fixture, "qrl_getBlockByNumber", hexutil.EncodeBig(number), false)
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
	want["rawHeader"] = call[string](ctx, fixture, "debug_getRawHeader", hash)
	want["raw"] = call[string](ctx, fixture, "debug_getRawBlock", hash)
	fees := testsuite.MustSucceed(fixture.node.Execution.FeeHistory(ctx, 1, number, nil))
	want["nextBaseFeePerGas"] = hexutil.EncodeBig(fees.BaseFee[1])
	delete(want, "parentHash")
	delete(want, "size")

	data := fixture.query(ctx, `{
		byNumber: block(number: %d) { %s }
		byHash: block(hash: "%s") { %[2]s }
	}`, number, blockFields, hash)
	gomega.Expect(data["byNumber"]).To(gomega.Equal(want), "block %d by number", number)
	gomega.Expect(data["byHash"]).To(gomega.Equal(want), "block %d by hash", number)
}
