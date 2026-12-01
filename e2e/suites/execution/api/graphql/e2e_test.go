//go:build e2e

package graphql

import (
	"testing"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	qrlwallet "github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
)

const specTimeout = ginkgo.SpecTimeout(time.Minute)

func TestE2E(t *testing.T) {
	testsuite.Run(t, "GraphQL E2E suite")
}

var _ = ginkgo.BeforeSuite(func(ctx ginkgo.SpecContext) {
	node = testsuite.MustSucceed(testsuite.LoadRuntime().PrimaryNode(ctx))
	url = node.Participant.Execution.GraphQLURL
	gomega.Expect(url).NotTo(gomega.BeEmpty())

	var wallet qrlwallet.Wallet
	wallet, minedTx, receipt = testsuite.NewFundedWallet(ctx, node)
	sendPending(ctx, wallet)
	deployEmitter(ctx)
}, ginkgo.NodeTimeout(5*time.Minute))

var _ = ginkgo.Describe("GraphQL API against a live qrl-package network", ginkgo.Serial, ginkgo.Label("e2e", "graphql"), func() {
	ginkgo.Describe("blocks", func() {
		ginkgo.It("resolves the latest block", expectLatestBlock, specTimeout)
		ginkgo.It("resolves a block by number and hash", expectBlocksByNumberAndHash, specTimeout)
		ginkgo.It("resolves a block with withdrawals", expectBlockWithWithdrawals, ginkgo.SpecTimeout(5*time.Minute))
		ginkgo.It("resolves a range of blocks", expectBlockRange, specTimeout)
	})

	ginkgo.Describe("transactions", func() {
		ginkgo.It("resolves a mined transaction", expectMinedTransactions, specTimeout)
		ginkgo.It("resolves a pending transaction", expectPendingTransaction, specTimeout)
		ginkgo.It("resolves a transaction's sender and recipient at a block", expectSenderAndRecipientAtBlock, specTimeout)
	})

	ginkgo.Describe("logs", func() {
		ginkgo.It("filters logs by address and topic", expectFilteredLogs, specTimeout)
		ginkgo.It("finds no logs of another address", expectNoLogsOfAnotherAddress, specTimeout)
	})
})
