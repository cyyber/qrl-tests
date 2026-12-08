//go:build e2e

package graphql

import (
	"context"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common/hexutil"
)

const blockFields = `number hash parent { hash } miner { address } stateRoot transactionsRoot receiptsRoot
	logsBloom extraData gasLimit gasUsed timestamp prevRandao: random baseFeePerGas nextBaseFeePerGas
	withdrawalsRoot withdrawals { index validatorIndex: validator address amount }
	transactionCount transactions { hash } rawHeader raw`

func (fixture *liveFixture) expectLatestBlock(ctx ginkgo.SpecContext) {
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	block := query(ctx, fixture.url, `{ block { number hash } }`)["block"].(jsonObject)
	number := testsuite.MustSucceed(hexutil.DecodeUint64(block["number"].(string)))
	gomega.Expect(number).To(gomega.BeNumerically(">=", latest))
	gomega.Expect(query(ctx, fixture.url, `{ block(number: %d) { hash } }`, number)["block"]).To(gomega.Equal(jsonObject{"hash": block["hash"]}))
}

func (fixture *liveFixture) expectMissingBlock(ctx ginkgo.SpecContext) {
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	gomega.Expect(query(ctx, fixture.url, `{ block(number: %d) { hash } }`, latest+1000)).To(gomega.HaveKeyWithValue("block", gomega.BeNil()))
}

func (fixture *liveFixture) expectBlocksByNumberAndHash(ctx ginkgo.SpecContext) {
	fixture.expectBlock(ctx, 0)
	// Every post-genesis block carries withdrawals, so this one covers the
	// withdrawal fields.
	number := fixture.receipt.BlockNumber.Uint64()
	block := fixture.expectBlock(ctx, number)
	gomega.Expect(block["withdrawals"]).NotTo(gomega.BeEmpty(), "block %d has no withdrawals", number)
	gomega.Expect(block["hash"]).To(gomega.Equal(fixture.receipt.BlockHash.Hex()))
	gomega.Expect(block["transactions"]).To(gomega.ContainElement(jsonObject{"hash": fixture.receipt.TxHash.Hex()}))
}

func (fixture *liveFixture) expectBlockRange(ctx ginkgo.SpecContext) {
	last := fixture.receipt.BlockNumber.Uint64()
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
	end := open[len(open)-1].(jsonObject)["number"].(string)
	gomega.Expect(hexutil.DecodeUint64(end)).To(gomega.BeNumerically(">=", latest))
}

// expectBlock checks that a block resolves to the same fields by number and
// by hash, that it has every field, and that it links to its parent.
func (fixture *liveFixture) expectBlock(ctx context.Context, number uint64) jsonObject {
	ginkgo.GinkgoHelper()
	block, _ := query(ctx, fixture.url, `{ block(number: %d) { %s } }`, number, blockFields)["block"].(jsonObject)
	gomega.Expect(block).NotTo(gomega.BeNil(), "block %d", number)
	gomega.Expect(block).To(gomega.HaveKeyWithValue("number", hexutil.EncodeUint64(number)))
	for field, value := range block {
		if field != "parent" {
			gomega.Expect(value).NotTo(gomega.BeNil(), "field %q of block %d", field, number)
		}
	}
	transactions := block["transactions"].([]any)
	gomega.Expect(block).To(gomega.HaveKeyWithValue("transactionCount", hexutil.EncodeUint64(uint64(len(transactions)))))

	hash := block["hash"].(string)
	byHash := query(ctx, fixture.url, `{ block(hash: "%s") { %s } }`, hash, blockFields)["block"]
	gomega.Expect(byHash).To(gomega.Equal(block), "block %d by hash", number)

	if number == 0 {
		gomega.Expect(block).To(gomega.HaveKeyWithValue("parent", gomega.BeNil()))
	} else {
		parent := query(ctx, fixture.url, `{ block(number: %d) { hash } }`, number-1)["block"]
		gomega.Expect(block).To(gomega.HaveKeyWithValue("parent", parent), "parent of block %d", number)
	}
	return block
}
