//go:build e2e

package graphql

import (
	"testing"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/core/types"
)

const specTimeout = ginkgo.SpecTimeout(time.Minute)

type liveFixture struct {
	node *live.Node
	url  string

	receipt *types.Receipt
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

			_, _, fixture.receipt = testsuite.NewFundedWallet(ctx, fixture.node)
		}, ginkgo.NodeTimeout(5*time.Minute))

		ginkgo.Describe("blocks", func() {
			ginkgo.It("resolves the latest block", func(ctx ginkgo.SpecContext) { fixture.expectLatestBlock(ctx) }, specTimeout)
			ginkgo.It("resolves a block by number and hash", func(ctx ginkgo.SpecContext) { fixture.expectBlocksByNumberAndHash(ctx) }, specTimeout)
			ginkgo.It("resolves a block with withdrawals", func(ctx ginkgo.SpecContext) { fixture.expectBlockWithWithdrawals(ctx) }, ginkgo.SpecTimeout(5*time.Minute))
			ginkgo.It("resolves a range of blocks", func(ctx ginkgo.SpecContext) { fixture.expectBlockRange(ctx) }, specTimeout)
		})
	},
)
