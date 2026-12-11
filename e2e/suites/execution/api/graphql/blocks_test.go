//go:build e2e

package graphql

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common/hexutil"
)

// Aliases name fields as JSON-RPC does.
const blockFields = `number hash parent { hash } miner { address } stateRoot transactionsRoot receiptsRoot
	logsBloom extraData gasLimit gasUsed timestamp prevRandao: random baseFeePerGas nextBaseFeePerGas
	withdrawalsRoot withdrawals { index validatorIndex: validator address amount }
	transactionCount transactions { hash } rawHeader raw`

func (fixture *liveFixture) expectLatestBlock(ctx ginkgo.SpecContext) {
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	block := query(ctx, fixture.url, `{ block { number hash } }`)["block"].(testsuite.JSONObject)
	number := testsuite.MustSucceed(hexutil.DecodeUint64(block["number"].(string)))
	gomega.Expect(number).To(gomega.BeNumerically(">=", latest))
	gomega.Expect(query(ctx, fixture.url, `{ block(number: %d) { hash } }`, number)["block"]).To(gomega.Equal(testsuite.JSONObject{"hash": block["hash"]}))
}

func (fixture *liveFixture) expectMissingBlock(ctx ginkgo.SpecContext) {
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	gomega.Expect(query(ctx, fixture.url, `{ block(number: %d) { hash } }`, latest+1000)).To(gomega.HaveKeyWithValue("block", gomega.BeNil()))
}

func (fixture *liveFixture) expectBlocksByNumberAndHash(ctx ginkgo.SpecContext) {
	fixture.expectBlock(ctx, 0)
	// Every post-genesis block carries withdrawals, so this one covers the
	// withdrawal fields.
	number := fixture.block.Number.Uint64()
	block := fixture.expectBlock(ctx, number)
	gomega.Expect(block["withdrawals"]).NotTo(gomega.BeEmpty(), "block %d has no withdrawals", number)
	gomega.Expect(block["hash"]).To(gomega.Equal(fixture.block.Hash().Hex()))
}

func (fixture *liveFixture) expectBlockRange(ctx ginkgo.SpecContext) {
	last := fixture.block.Number.Uint64()
	var want []any
	for number := last - 1; number <= last; number++ {
		want = append(want, query(ctx, fixture.url, `{ block(number: %d) { number hash } }`, number)["block"])
	}
	gomega.Expect(query(ctx, fixture.url, `{ blocks(from: %d, to: %d) { number hash } }`, last-1, last)["blocks"]).To(gomega.Equal(want))

	// Without an end, the range ends at the latest block.
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	open := query(ctx, fixture.url, `{ blocks(from: %d) { number hash } }`, last-1)["blocks"].([]any)
	gomega.Expect(len(open)).To(gomega.BeNumerically(">=", latest-last+2))
	gomega.Expect(open[:2]).To(gomega.Equal(want))
	end := open[len(open)-1].(testsuite.JSONObject)["number"]
	gomega.Expect(end).To(gomega.Equal(hexutil.EncodeUint64(last - 2 + uint64(len(open)))))
}

func (fixture *liveFixture) expectBlock(ctx context.Context, number uint64) testsuite.JSONObject {
	ginkgo.GinkgoHelper()
	block, _ := query(ctx, fixture.url, `{ block(number: %d) { %s } }`, number, blockFields)["block"].(testsuite.JSONObject)
	gomega.Expect(block).NotTo(gomega.BeNil(), "block %d", number)
	for field, value := range block {
		if field != "parent" {
			gomega.Expect(value).NotTo(gomega.BeNil(), "field %q of block %d", field, number)
		}
	}

	hash := block["hash"].(string)
	byHash := query(ctx, fixture.url, `{ block(hash: "%s") { %s } }`, hash, blockFields)["block"]
	gomega.Expect(byHash).To(gomega.Equal(block), "block %d by hash", number)

	fixture.expectBlockMatchesRPC(ctx, number, block)
	return block
}

// expectBlockMatchesRPC checks every field of a GraphQL block against
// JSON-RPC: the block, its raw header and encoding, and the next base fee.
func (fixture *liveFixture) expectBlockMatchesRPC(ctx context.Context, number uint64, block testsuite.JSONObject) {
	ginkgo.GinkgoHelper()
	want := testsuite.Call[testsuite.JSONObject](ctx, fixture.node, "qrl_getBlockByNumber", hexutil.EncodeUint64(number), false)
	hash := want["hash"].(string)

	want["parent"] = nil
	if number > 0 {
		want["parent"] = testsuite.JSONObject{"hash": want["parentHash"]}
	}
	want["miner"] = account(want["miner"])
	hashes := want["transactions"].([]any)
	transactions := make([]any, len(hashes))
	for i, txHash := range hashes {
		transactions[i] = testsuite.JSONObject{"hash": txHash}
	}
	want["transactions"] = transactions
	want["transactionCount"] = hexutil.EncodeUint64(uint64(len(hashes)))
	want["rawHeader"] = testsuite.Call[string](ctx, fixture.node, "debug_getRawHeader", hash)
	want["raw"] = testsuite.Call[string](ctx, fixture.node, "debug_getRawBlock", hash)
	fees := testsuite.MustSucceed(fixture.node.Execution.FeeHistory(ctx, 1, new(big.Int).SetUint64(number), nil))
	want["nextBaseFeePerGas"] = hexutil.EncodeBig(fees.BaseFee[1])
	delete(want, "parentHash")
	delete(want, "size")

	gomega.Expect(block).To(gomega.Equal(want), "block %d against JSON-RPC", number)
}
