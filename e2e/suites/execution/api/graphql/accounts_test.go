//go:build e2e

package graphql

import (
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
)

func (fixture *liveFixture) expectAccount(ctx ginkgo.SpecContext) {
	balance := hexutil.EncodeBig(fixture.minedTx.Value())
	blockNumber := fixture.receipt.BlockNumber.Uint64()
	data := fixture.query(ctx, `{
		before: block(number: %d) { account(address: "%s") { balance } }
		block(number: %d) { account(address: "%[2]s") { address balance transactionCount code storage(slot: "%[4]s") } }
		pending { account(address: "%[2]s") { address balance transactionCount } }
	}`, blockNumber-1, fixture.sender.Hex(), blockNumber, common.StorageKey{}.Hex())
	gomega.Expect(data["before"]).To(gomega.Equal(object{"account": object{"balance": "0x0"}}))
	gomega.Expect(data["block"]).To(gomega.Equal(object{"account": object{
		"address":          fixture.sender.Hex(),
		"balance":          balance,
		"transactionCount": "0x0",
		"code":             "0x",
		"storage":          common.StorageValue64{}.Hex(),
	}}))
	gomega.Expect(data["pending"]).To(gomega.Equal(object{"account": object{
		"address":          fixture.sender.Hex(),
		"balance":          balance,
		"transactionCount": "0x1",
	}}))
}

func (fixture *liveFixture) expectContract(ctx ginkgo.SpecContext) {
	code := testsuite.MustSucceed(fixture.node.Execution.CodeAt(ctx, fixture.emitter, fixture.storeReceipt.BlockNumber))
	gomega.Expect(code).NotTo(gomega.BeEmpty())

	storeBlock := fixture.storeReceipt.BlockNumber.Uint64()
	data := fixture.query(ctx, `{
		before: block(number: %d) { account(address: "%s") { storage(slot: "%s") } }
		block(number: %d) { account(address: "%[2]s") { code transactionCount storage(slot: "%[3]s") } }
	}`, storeBlock-1, fixture.emitter.Hex(), common.StorageKey{}.Hex(), storeBlock)
	gomega.Expect(data["before"]).To(gomega.Equal(object{"account": object{
		"storage": common.StorageValue64{63: 1}.Hex(),
	}}))
	gomega.Expect(data["block"]).To(gomega.Equal(object{"account": object{
		"code":             hexutil.Encode(code),
		"transactionCount": "0x1",
		"storage":          common.StorageValue64{63: 6}.Hex(),
	}}))
}
