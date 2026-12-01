//go:build e2e

package graphql

import (
	"fmt"
	"math"

	"github.com/cyyber/qrl-tests/e2e/internal/graphql"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	"github.com/cyyber/qrl-tests/e2e/suites/execution/abi/contracts"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
)

func (fixture *liveFixture) expectFeesChainIDAndSyncState(ctx ginkgo.SpecContext) {
	data := fixture.query(ctx, `{ gasPrice maxPriorityFeePerGas chainID syncing { currentBlock } }`)
	tip := testsuite.MustSucceed(hexutil.DecodeUint64(data["maxPriorityFeePerGas"].(string)))
	price := testsuite.MustSucceed(hexutil.DecodeUint64(data["gasPrice"].(string)))

	gomega.Expect(tip).To(gomega.BeNumerically(">", 0))
	gomega.Expect(price).To(gomega.BeNumerically(">", tip))
	gomega.Expect(data["chainID"]).To(gomega.Equal(hexutil.EncodeBig(fixture.node.ChainID)))
	gomega.Expect(data["syncing"]).To(gomega.BeNil())
}

func (fixture *liveFixture) expectMissing(ctx ginkgo.SpecContext) {
	data := fixture.query(ctx, `{
		transaction(hash: "%s") { hash }
		block(number: %d) { hash }
		negative: block(number: -1) { hash }
		blocks(from: %[2]d, to: %[2]d) { hash }
		latest: block { transactionAt(index: %[2]d) { hash } }
	}`, common.Hash{}.Hex(), math.MaxInt32)
	gomega.Expect(data).To(gomega.Equal(object{
		"transaction": nil,
		"block":       nil,
		"negative":    nil,
		"blocks":      []any{},
		"latest":      object{"transactionAt": nil},
	}))

	// A range that runs past the head ends at it.
	from := fixture.receipt.BlockNumber.Uint64()
	before := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	blocks := fixture.query(ctx, `{ blocks(from: %d, to: %d) { number } }`, from, math.MaxInt32)["blocks"].([]any)
	after := testsuite.MustSucceed(fixture.node.Execution.BlockNumber(ctx))
	gomega.Expect(len(blocks)).To(gomega.And(
		gomega.BeNumerically(">=", before-from+1), gomega.BeNumerically("<=", after-from+1)))
	gomega.Expect(blocks[0]).To(gomega.Equal(object{"number": hexutil.EncodeUint64(from)}))
}

func (fixture *liveFixture) expectRejectedRequests(ctx ginkgo.SpecContext) {
	unfunded := fmt.Sprintf("block(number: %d)", fixture.receipt.BlockNumber.Uint64()-1)
	transfer := fmt.Sprintf(`{from: "%s", to: "%s", value: "0x1"}`, fixture.sender.Hex(), recipient.Hex())
	parsed := testsuite.MustSucceed(contracts.EventEmitterMetaData.GetAbi())
	reverting := hexutil.Encode(testsuite.MustSucceed(parsed.Pack("failReason")))
	for _, test := range []struct{ query, want string }{
		{fmt.Sprintf(`{ block(hash: "%s") { number } }`, common.Hash{}.Hex()), "hex string has length 64, want 128"},
		{fmt.Sprintf(`{ transaction(hash: "%s") { hash } }`, common.Hash512{}.Hex()), "hex string has length 128, want 64"},
		{fmt.Sprintf(`{ block(number: 0, hash: "%s") { number } }`, fixture.receipt.BlockHash.Hex()), "only one of number or hash must be specified"},
		{fmt.Sprintf(`{ block(hash: "%s") { number } }`, common.Hash512{}.Hex()), "header for hash not found"},
		{`{ blocks(to: 1) { number } }`, "from block number must be specified"},
		{`{ blocks(from: 1, to: 0) { number } }`, "invalid from and to block combination"},
		{`{ logs(filter: {fromBlock: 1, toBlock: 0}) { index } }`, "invalid from and to block combination"},
		{fmt.Sprintf(`{ block { call(data: {to: "%s", gas: 20999}) { status } } }`, recipient.Hex()), "intrinsic gas too low"},
		{fmt.Sprintf(`{ %s { call(data: %s) { status } } }`, unfunded, transfer), "insufficient funds"},
		{fmt.Sprintf(`{ %s { estimateGas(data: %s) } }`, unfunded, transfer), "insufficient funds"},
		{fmt.Sprintf(`{ block { estimateGas(data: {to: "%s", data: "%s"}) } }`, fixture.emitter.Hex(), reverting), "execution reverted"},
		{`mutation { sendRawTransaction(data: "0x00") }`, "typed transaction too short"},
		{fmt.Sprintf(`mutation { sendRawTransaction(data: "%s") }`, encode(fixture.pendingTx)), "already known"},
	} {
		_, err := graphql.Query(ctx, fixture.url, test.query)
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring(test.want)), "query %.100s", test.query)
	}
}
