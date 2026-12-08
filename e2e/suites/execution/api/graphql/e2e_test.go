//go:build e2e

package graphql

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/graphql"
	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/core/types"
)

const specTimeout = ginkgo.SpecTimeout(time.Minute)

type liveFixture struct {
	node  *live.Node
	url   string
	block *types.Header
}

func query(ctx context.Context, endpoint, format string, args ...any) testsuite.JSONObject {
	ginkgo.GinkgoHelper()
	return testsuite.MustSucceed(graphql.Query(ctx, endpoint, fmt.Sprintf(format, args...)))
}

// call returns the result of a JSON-RPC method.
func call[T any](ctx context.Context, fixture *liveFixture, method string, args ...any) T {
	ginkgo.GinkgoHelper()
	var result T
	gomega.Expect(fixture.node.Execution.Client().CallContext(ctx, &result, method, args...)).To(gomega.Succeed(), "%s%v", method, args)
	return result
}

// account is the GraphQL account of a JSON-RPC address, which may be null.
func account(address any) any {
	if address == nil {
		return nil
	}
	return testsuite.JSONObject{"address": address}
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

			fixture.block = testsuite.MustSucceed(fixture.node.Execution.HeaderByNumber(ctx, nil))
			gomega.Expect(fixture.block.Number.Sign()).To(gomega.BeNumerically(">", 0), "the chain is still at genesis")
		}, ginkgo.NodeTimeout(5*time.Minute))

		ginkgo.Describe("blocks", func() {
			ginkgo.It("resolves the latest block", func(ctx ginkgo.SpecContext) { fixture.expectLatestBlock(ctx) }, specTimeout)
			ginkgo.It("returns no block past the head", func(ctx ginkgo.SpecContext) { fixture.expectMissingBlock(ctx) }, specTimeout)
			ginkgo.It("resolves a block by number and hash", func(ctx ginkgo.SpecContext) { fixture.expectBlocksByNumberAndHash(ctx) }, specTimeout)
			ginkgo.It("resolves a range of blocks", func(ctx ginkgo.SpecContext) { fixture.expectBlockRange(ctx) }, specTimeout)
		})
	},
)
