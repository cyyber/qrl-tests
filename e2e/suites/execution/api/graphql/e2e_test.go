//go:build e2e

package graphql

import (
	"testing"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	qrlwallet "github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
)

const specTimeout = ginkgo.SpecTimeout(time.Minute)

var recipient = common.BytesToAddress([]byte("graphql e2e recipient"))

type liveFixture struct {
	node    *live.Node
	url     string
	sender  common.Address
	emitter common.Address

	minedTx       *types.Transaction
	receipt       *types.Receipt
	pendingTx     *types.Transaction
	deployReceipt *types.Receipt
	storeReceipt  *types.Receipt
	revertReceipt *types.Receipt
}

func TestE2E(t *testing.T) {
	testsuite.Run(t, "GraphQL E2E suite")
}

var _ = ginkgo.Describe(
	"GraphQL API against a live qrl-package network",
	ginkgo.Serial,
	ginkgo.Ordered,
	ginkgo.ContinueOnFailure,
	ginkgo.Label("e2e", "graphql"),
	func() {
		var fixture *liveFixture

		ginkgo.BeforeAll(func(ctx ginkgo.SpecContext) {
			fixture = new(liveFixture)
			fixture.node = testsuite.MustSucceed(testsuite.LoadRuntime().PrimaryNode(ctx))
			fixture.url = fixture.node.Participant.Execution.GraphQLURL
			gomega.Expect(fixture.url).NotTo(gomega.BeEmpty())

			var wallet qrlwallet.Wallet
			wallet, fixture.minedTx, fixture.receipt = testsuite.NewFundedWallet(ctx, fixture.node)
			fixture.sender = common.Address(wallet.GetAddress())
			fixture.sendPending(ctx, wallet)
			fixture.deployEmitter(ctx)
		}, ginkgo.NodeTimeout(5*time.Minute))

		ginkgo.Describe("blocks", func() {
			ginkgo.It("resolves the latest block", func(ctx ginkgo.SpecContext) { fixture.expectLatestBlock(ctx) }, specTimeout)
			ginkgo.It("resolves a block by number and hash", func(ctx ginkgo.SpecContext) { fixture.expectBlocksByNumberAndHash(ctx) }, specTimeout)
			ginkgo.It("resolves a block with withdrawals", func(ctx ginkgo.SpecContext) { fixture.expectBlockWithWithdrawals(ctx) }, ginkgo.SpecTimeout(5*time.Minute))
			ginkgo.It("resolves a range of blocks", func(ctx ginkgo.SpecContext) { fixture.expectBlockRange(ctx) }, specTimeout)
		})

		ginkgo.Describe("transactions", func() {
			ginkgo.It("resolves a mined transaction", func(ctx ginkgo.SpecContext) { fixture.expectMinedTransactions(ctx) }, specTimeout)
			ginkgo.It("resolves a pending transaction", func(ctx ginkgo.SpecContext) { fixture.expectPendingTransaction(ctx) }, specTimeout)
			ginkgo.It("resolves a transaction's sender and recipient at a block", func(ctx ginkgo.SpecContext) { fixture.expectSenderAndRecipientAtBlock(ctx) }, specTimeout)
		})

		ginkgo.Describe("logs", func() {
			ginkgo.It("filters logs by address and topic", func(ctx ginkgo.SpecContext) { fixture.expectFilteredLogs(ctx) }, specTimeout)
			ginkgo.It("finds no logs of another address", func(ctx ginkgo.SpecContext) { fixture.expectNoLogsOfAnotherAddress(ctx) }, specTimeout)
		})

		ginkgo.Describe("accounts", func() {
			ginkgo.It("resolves an account", func(ctx ginkgo.SpecContext) { fixture.expectAccount(ctx) }, specTimeout)
			ginkgo.It("resolves a contract", func(ctx ginkgo.SpecContext) { fixture.expectContract(ctx) }, specTimeout)
		})

		ginkgo.Describe("calls", func() {
			ginkgo.It("runs a transfer and estimates its gas", func(ctx ginkgo.SpecContext) { fixture.expectTransferCall(ctx) }, specTimeout)
			ginkgo.It("runs a contract call and estimates its gas", func(ctx ginkgo.SpecContext) { fixture.expectContractCall(ctx) }, specTimeout)
			ginkgo.It("returns the revert data of a call that reverts", func(ctx ginkgo.SpecContext) { fixture.expectRevertedCall(ctx) }, specTimeout)
		})

		ginkgo.Describe("requests", func() {
			ginkgo.It("resolves the gas price, priority fee, chain ID and sync state", func(ctx ginkgo.SpecContext) { fixture.expectFeesChainIDAndSyncState(ctx) }, specTimeout)
			ginkgo.It("returns null or an empty list for what the chain does not have", func(ctx ginkgo.SpecContext) { fixture.expectMissing(ctx) }, specTimeout)
			ginkgo.It("rejects invalid requests", func(ctx ginkgo.SpecContext) { fixture.expectRejectedRequests(ctx) }, specTimeout)
		})
	},
)
