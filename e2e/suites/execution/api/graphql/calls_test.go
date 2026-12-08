//go:build e2e

package graphql

import (
	"fmt"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	"github.com/cyyber/qrl-tests/e2e/suites/execution/abi/contracts"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/accounts/abi"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/params"
)

func (fixture *liveFixture) expectTransferCall(ctx ginkgo.SpecContext) {
	transfer := fmt.Sprintf(`{from: "%s", to: "%s", value: "0x1"}`, fixture.node.Address.Hex(), recipient.Hex())
	selection := fmt.Sprintf(`call(data: %[1]s) { data gasUsed status } estimateGas(data: %[1]s)`, transfer)
	data := fixture.query(ctx, `{ block(number: %d) { %s } pending { %[2]s } }`, fixture.receipt.BlockNumber, selection)
	gas := hexutil.EncodeUint64(params.TxGas)
	for _, state := range []string{"block", "pending"} {
		gomega.Expect(data[state]).To(gomega.Equal(object{
			"call":        object{"data": "0x", "gasUsed": gas, "status": "0x1"},
			"estimateGas": gas,
		}), "state %q", state)
	}
}

func (fixture *liveFixture) expectContractCall(ctx ginkgo.SpecContext) {
	parsed := testsuite.MustSucceed(contracts.EventEmitterMetaData.GetAbi())
	input := hexutil.Encode(testsuite.MustSucceed(parsed.Pack("observe")))
	args := object{"from": fixture.node.Address, "to": fixture.emitter, "data": input}
	graphQLArgs := fmt.Sprintf(`{from: "%s", to: "%s", data: "%s"}`, fixture.node.Address.Hex(), fixture.emitter.Hex(), input)

	var results []any
	storeBlock := fixture.storeReceipt.BlockNumber.Uint64()
	for _, number := range []uint64{storeBlock - 1, storeBlock} {
		block := fixture.query(ctx, `{ block(number: %d) { call(data: %s) { data status } estimateGas(data: %[2]s) } }`, number, graphQLArgs)["block"].(object)
		arg := hexutil.EncodeUint64(number)
		result := call[string](ctx, fixture, "qrl_call", args, arg)
		gomega.Expect(block["call"]).To(gomega.Equal(object{"data": result, "status": "0x1"}), "block %d", number)
		gomega.Expect(block["estimateGas"]).To(gomega.Equal(call[string](ctx, fixture, "qrl_estimateGas", args, arg)), "block %d", number)
		results = append(results, result)
	}
	gomega.Expect(results[0]).NotTo(gomega.Equal(results[1]))

	pending := fixture.query(ctx, `{ pending { call(data: %s) { data status } } }`, graphQLArgs)["pending"]
	gomega.Expect(pending).To(gomega.Equal(object{"call": object{"data": results[1], "status": "0x1"}}))
}

func (fixture *liveFixture) expectRevertedCall(ctx ginkgo.SpecContext) {
	parsed := testsuite.MustSucceed(contracts.EventEmitterMetaData.GetAbi())
	input := hexutil.Encode(testsuite.MustSucceed(parsed.Pack("failReason")))
	block := fixture.query(ctx, `{ block { call(data: {to: "%s", data: "%s"}) { data status } } }`, fixture.emitter.Hex(), input)["block"].(object)
	result := block["call"].(object)
	gomega.Expect(result["status"]).To(gomega.Equal("0x0"))
	gomega.Expect(abi.UnpackRevert(testsuite.MustSucceed(hexutil.Decode(result["data"].(string))))).To(gomega.Equal("VM standard revert reason"))
}
