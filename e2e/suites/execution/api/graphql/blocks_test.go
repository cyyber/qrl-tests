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

// Fields every block has; parent is null for the genesis block.
var requiredBlockFields = []string{
	"number", "hash", "miner", "stateRoot", "transactionsRoot", "receiptsRoot", "logsBloom",
	"extraData", "gasLimit", "gasUsed", "timestamp", "prevRandao", "baseFeePerGas", "nextBaseFeePerGas",
	"withdrawalsRoot", "withdrawals", "transactionCount", "transactions", "rawHeader", "raw",
}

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
	block := fixture.expectBlock(ctx, number)
	gomega.Expect(block["withdrawals"]).NotTo(gomega.BeEmpty(), "withdrawals of block %d", number)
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

// expectBlock checks that a block resolves to the same fields by number and
// by hash, that it has every field, and that it links to its parent. It
// returns the block.
func (fixture *liveFixture) expectBlock(ctx context.Context, number *big.Int) object {
	ginkgo.GinkgoHelper()
	block := fixture.query(ctx, `{ block(number: %d) { %s } }`, number, blockFields)["block"].(object)
	gomega.Expect(block).To(gomega.HaveKeyWithValue("number", hexutil.EncodeBig(number)))
	for _, field := range requiredBlockFields {
		gomega.Expect(block).To(gomega.HaveKeyWithValue(field, gomega.Not(gomega.BeNil())), "field %q of block %d", field, number)
	}
	transactions := block["transactions"].([]any)
	gomega.Expect(block).To(gomega.HaveKeyWithValue("transactionCount", hexutil.EncodeUint64(uint64(len(transactions)))))

	hash := block["hash"].(string)
	byHash := fixture.query(ctx, `{ block(hash: "%s") { %s } }`, hash, blockFields)["block"]
	gomega.Expect(byHash).To(gomega.Equal(block), "block %d by hash", number)

	if number.Sign() == 0 {
		gomega.Expect(block).To(gomega.HaveKeyWithValue("parent", gomega.BeNil()))
	} else {
		parent := fixture.query(ctx, `{ block(number: %d) { hash } }`, new(big.Int).Sub(number, common.Big1))["block"]
		gomega.Expect(block).To(gomega.HaveKeyWithValue("parent", parent), "parent of block %d", number)
	}
	return block
}
