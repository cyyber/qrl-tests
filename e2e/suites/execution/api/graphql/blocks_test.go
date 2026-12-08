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
)

// Aliases name fields as JSON-RPC does.
const blockFields = `number hash parent { hash } miner { address } stateRoot transactionsRoot receiptsRoot
	logsBloom extraData gasLimit gasUsed timestamp prevRandao: random baseFeePerGas nextBaseFeePerGas
	withdrawalsRoot withdrawals { index validatorIndex: validator address amount }
	transactionCount transactions { hash } rawHeader raw`

// Fields every block has; parent is null for the genesis block.
var requiredBlockFields = []string{
	"number", "hash", "miner", "stateRoot", "transactionsRoot", "receiptsRoot", "logsBloom",
	"extraData", "gasLimit", "gasUsed", "timestamp", "prevRandao", "baseFeePerGas", "nextBaseFeePerGas",
	"withdrawalsRoot", "withdrawals", "transactionCount", "transactions", "rawHeader", "raw",
}

func (fixture *liveFixture) expectLatestBlock(ctx ginkgo.SpecContext) {
	latest := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	block := query(ctx, fixture.url, `{ block { number } }`)["block"].(jsonObject)
	gomega.Expect(hexutil.DecodeUint64(block["number"].(string))).To(gomega.BeNumerically(">=", latest))
}

func (fixture *liveFixture) expectBlocksByNumberAndHash(ctx ginkgo.SpecContext) {
	fixture.expectBlock(ctx, new(big.Int))
	// Every post-genesis block carries withdrawals, so this one covers the
	// withdrawal fields.
	block := fixture.expectBlock(ctx, fixture.receipt.BlockNumber)
	gomega.Expect(block["withdrawals"]).NotTo(gomega.BeEmpty(), "block %d has no withdrawals", fixture.receipt.BlockNumber)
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
}

// expectBlock checks that a block resolves to the same fields by number and
// by hash, that it has every field, and that it links to its parent. It
// returns the block.
func (fixture *liveFixture) expectBlock(ctx context.Context, number *big.Int) jsonObject {
	ginkgo.GinkgoHelper()
	block := query(ctx, fixture.url, `{ block(number: %d) { %s } }`, number, blockFields)["block"].(jsonObject)
	gomega.Expect(block).To(gomega.HaveKeyWithValue("number", hexutil.EncodeBig(number)))
	for _, field := range requiredBlockFields {
		gomega.Expect(block).To(gomega.HaveKeyWithValue(field, gomega.Not(gomega.BeNil())), "field %q of block %d", field, number)
	}
	transactions := block["transactions"].([]any)
	gomega.Expect(block).To(gomega.HaveKeyWithValue("transactionCount", hexutil.EncodeUint64(uint64(len(transactions)))))

	hash := block["hash"].(string)
	byHash := query(ctx, fixture.url, `{ block(hash: "%s") { %s } }`, hash, blockFields)["block"]
	gomega.Expect(byHash).To(gomega.Equal(block), "block %d by hash", number)

	if number.Sign() == 0 {
		gomega.Expect(block).To(gomega.HaveKeyWithValue("parent", gomega.BeNil()))
	} else {
		parent := query(ctx, fixture.url, `{ block(number: %d) { hash } }`, new(big.Int).Sub(number, common.Big1))["block"]
		gomega.Expect(block).To(gomega.HaveKeyWithValue("parent", parent), "parent of block %d", number)
	}
	return block
}
