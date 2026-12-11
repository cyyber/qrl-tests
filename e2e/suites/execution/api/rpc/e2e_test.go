//go:build e2e

package rpc

import (
	"context"
	"testing"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/chaininfo"
	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/core/types"
)

const specTimeout = ginkgo.SpecTimeout(5 * time.Minute)

type liveFixture struct {
	node  *live.Node
	chain chaininfo.Info
	block *types.Header
}

func callObject(ctx context.Context, node *live.Node, method string, args ...any) testsuite.JSONObject {
	ginkgo.GinkgoHelper()
	result := testsuite.Call[testsuite.JSONObject](ctx, node, method, args...)
	gomega.Expect(result).NotTo(gomega.BeNil(), "%s%v returned null", method, args)
	return result
}

func TestE2E(t *testing.T) {
	testsuite.Run(t, "JSON-RPC E2E suite")
}

var _ = ginkgo.Describe(
	"JSON-RPC API against a live qrl-package network",
	ginkgo.Serial,
	ginkgo.Ordered,
	ginkgo.ContinueOnFailure,
	ginkgo.Label("e2e", "rpc"),
	func() {
		fixture := new(liveFixture)

		ginkgo.BeforeAll(func(ctx ginkgo.SpecContext) {
			fixture.node = testsuite.MustSucceed(testsuite.LoadRuntime().PrimaryNode(ctx))
			fixture.chain = testsuite.MustSucceed(chaininfo.Load(ctx, fixture.node.Beacon))
			testsuite.WaitForFinalizedBlock(ctx, fixture.node.Execution, fixture.chain, 1)
			fixture.block = testsuite.MustSucceed(fixture.node.Execution.HeaderByNumber(ctx, nil))
		}, ginkgo.NodeTimeout(10*time.Minute))

		ginkgo.Describe("blocks", func() {
			for _, tag := range fixture.blockTags() {
				ginkgo.It("decodes the header and block of "+tag.name+" with every field Zond has from genesis", func(ctx ginkgo.SpecContext) { fixture.expectBlock(ctx, tag) }, specTimeout)
			}
			ginkgo.It("orders the finalized and safe blocks behind the head and the latest block", func(ctx ginkgo.SpecContext) { fixture.expectBlockTagOrder(ctx) }, specTimeout)
			ginkgo.It("finds no header or block for an unknown hash", func(ctx ginkgo.SpecContext) { fixture.expectUnknownBlock(ctx) }, specTimeout)
			ginkgo.It("finds no header or block past the head", func(ctx ginkgo.SpecContext) { fixture.expectBlockPastHead(ctx) }, specTimeout)
			ginkgo.It("rejects an unknown block tag and a block number above int64", func(ctx ginkgo.SpecContext) { fixture.expectInvalidBlockArgument(ctx) }, specTimeout)
		})
	},
)
