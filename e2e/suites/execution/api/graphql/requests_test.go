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

func expectFeesChainIDAndSyncState(ctx ginkgo.SpecContext) {
	data := query(ctx, `{ gasPrice maxPriorityFeePerGas chainID syncing { currentBlock } }`)
	tip := testsuite.MustSucceed(hexutil.DecodeUint64(data["maxPriorityFeePerGas"].(string)))
	price := testsuite.MustSucceed(hexutil.DecodeUint64(data["gasPrice"].(string)))

	gomega.Expect(tip).To(gomega.BeNumerically(">", 0))
	gomega.Expect(price).To(gomega.BeNumerically(">", tip))
	gomega.Expect(data["chainID"]).To(gomega.Equal(hexutil.EncodeBig(node.ChainID)))
	gomega.Expect(data["syncing"]).To(gomega.BeNil())
}

func expectMissing(ctx ginkgo.SpecContext) {
	data := query(ctx, `{
		transaction(hash: "%s") { hash }
		block(number: %d) { hash }
		blocks(from: %[2]d, to: %[2]d) { hash }
		latest: block { transactionAt(index: %[2]d) { hash } }
	}`, common.Hash{}.Hex(), math.MaxInt32)
	gomega.Expect(data).To(gomega.Equal(object{
		"transaction": nil,
		"block":       nil,
		"blocks":      []any{},
		"latest":      object{"transactionAt": nil},
	}))
}

func expectRejectedRequests(ctx ginkgo.SpecContext) {
	unfunded := fmt.Sprintf("block(number: %d)", receipt.BlockNumber.Uint64()-1)
	transfer := fmt.Sprintf(`{from: "%s", to: "%s", value: "0x1"}`, sender.Hex(), recipient.Hex())
	parsed := testsuite.MustSucceed(contracts.EventEmitterMetaData.GetAbi())
	reverting := hexutil.Encode(testsuite.MustSucceed(parsed.Pack("failReason")))
	for _, test := range []struct{ query, want string }{
		{fmt.Sprintf(`{ block(hash: "%s") { number } }`, common.Hash{}.Hex()), "hex string has length 64, want 128"},
		{fmt.Sprintf(`{ transaction(hash: "%s") { hash } }`, common.Hash512{}.Hex()), "hex string has length 128, want 64"},
		{fmt.Sprintf(`{ block(number: 0, hash: "%s") { number } }`, receipt.BlockHash.Hex()), "only one of number or hash must be specified"},
		{`{ blocks(from: 1, to: 0) { number } }`, "invalid from and to block combination"},
		{`{ logs(filter: {fromBlock: 1, toBlock: 0}) { index } }`, "invalid from and to block combination"},
		{fmt.Sprintf(`{ block { call(data: {to: "%s", gas: 20999}) { status } } }`, recipient.Hex()), "intrinsic gas too low"},
		{fmt.Sprintf(`{ %s { call(data: %s) { status } } }`, unfunded, transfer), "insufficient funds"},
		{fmt.Sprintf(`{ %s { estimateGas(data: %s) } }`, unfunded, transfer), "insufficient funds"},
		{fmt.Sprintf(`{ block { estimateGas(data: {to: "%s", data: "%s"}) } }`, emitter.Hex(), reverting), "execution reverted"},
		{`mutation { sendRawTransaction(data: "0x00") }`, "typed transaction too short"},
		{fmt.Sprintf(`mutation { sendRawTransaction(data: "%s") }`, encode(pendingTx)), "already known"},
	} {
		_, err := graphql.Query(ctx, url, test.query)
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring(test.want)), "query %.100s", test.query)
	}
}
