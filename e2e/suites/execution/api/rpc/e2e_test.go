//go:build e2e

package rpc

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/chaininfo"
	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	qrlwallet "github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	gorpc "github.com/theQRL/go-qrl/rpc"
)

const specTimeout = ginkgo.SpecTimeout(5 * time.Minute)

type liveFixture struct {
	node  *live.Node
	chain chaininfo.Info
	// block is the mined transaction's block, which the block tags name by
	// number and by hash.
	block   *types.Header
	mined   *types.Transaction
	receipt *types.Receipt

	// pending stays in the pool; sender is its account.
	pending *types.Transaction
	sender  common.Address
	emitter common.Address
	// account is the node's own account, which clef signs for.
	account common.Address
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
			// The pending transaction blocks its sender's later nonces, so the
			// shared wallet does not send it.
			var wallet qrlwallet.Wallet
			wallet, fixture.mined, fixture.receipt = testsuite.NewFundedWallet(ctx, fixture.node)
			fixture.block = testsuite.MustSucceed(fixture.node.Execution.HeaderByHash(ctx, fixture.receipt.BlockHash))
			fixture.sendPendingTransaction(ctx, wallet)
			fixture.deployEmitter(ctx)
			fixture.account = fixture.nodeAccount(ctx)
			testsuite.WaitForFinalizedBlock(ctx, fixture.node.Execution, fixture.chain, 1)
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

		ginkgo.Describe("transactions", func() {
			for _, tag := range fixture.blockTags() {
				ginkgo.It("decodes the transactions of "+tag.name+" in full", func(ctx ginkgo.SpecContext) { fixture.expectBlockTransactions(ctx, tag) }, specTimeout)
				if !tag.pending {
					ginkgo.It("decodes the receipts of "+tag.name+" with their type, status and effective gas price", func(ctx ginkgo.SpecContext) { fixture.expectBlockReceipts(ctx, tag) }, specTimeout)
				}
			}
			ginkgo.It("counts the transactions of a block by hash and by number", func(ctx ginkgo.SpecContext) { fixture.expectTransactionCount(ctx) }, specTimeout)
			ginkgo.It("counts no transactions for an unknown block hash or a block past the head", func(ctx ginkgo.SpecContext) { fixture.expectNoTransactionCount(ctx) }, specTimeout)
			ginkgo.It("decodes a pending block that has a transaction, and keeps the sender the API returned", func(ctx ginkgo.SpecContext) { fixture.expectPendingBlock(ctx) }, specTimeout)
			ginkgo.It("decodes a mined transaction and its receipt by hash and by block position", func(ctx ginkgo.SpecContext) { fixture.expectMinedTransaction(ctx) }, specTimeout)
			ginkgo.It("decodes a pending transaction, which has no block or receipt yet", func(ctx ginkgo.SpecContext) { fixture.expectPendingTransaction(ctx) }, specTimeout)
			ginkgo.It("lists a pending transaction of the node's account", func(ctx ginkgo.SpecContext) { fixture.expectNodePendingTransaction(ctx) }, specTimeout)
			ginkgo.It("returns the pool's content, by account too, with its inspection and status", func(ctx ginkgo.SpecContext) { fixture.expectPoolContent(ctx) }, specTimeout)
		})

		ginkgo.Describe("state", func() {
			ginkgo.It("reads the pending state, which the pool's transaction has not changed", func(ctx ginkgo.SpecContext) { fixture.expectPendingState(ctx) }, specTimeout)
			ginkgo.It("calls a contract at the latest block, at a block hash and in the pending state", func(ctx ginkgo.SpecContext) { fixture.expectCalls(ctx) }, specTimeout)
		})

		ginkgo.Describe("fees", func() {
			ginkgo.It("suggests a gas price above the priority fee, and counts the node's peers", func(ctx ginkgo.SpecContext) { fixture.expectGasPriceAndPeers(ctx) }, specTimeout)
			ginkgo.It("reports the base fees of a fee history ending at the latest block", func(ctx ginkgo.SpecContext) { fixture.expectFeeHistory(ctx, nil) }, specTimeout)
			ginkgo.It("reports the base fees of a fee history ending at the pending block", func(ctx ginkgo.SpecContext) {
				fixture.expectFeeHistory(ctx, big.NewInt(int64(gorpc.PendingBlockNumber)))
			}, specTimeout)
		})

		ginkgo.Describe("node", func() {
			ginkgo.It("reports the chain and network IDs the beacon node follows", func(ctx ginkgo.SpecContext) { fixture.expectChainAndNetwork(ctx) }, specTimeout)
			ginkgo.It("names its client and reports that it is not syncing", func(ctx ginkgo.SpecContext) { fixture.expectClientAndSync(ctx) }, specTimeout)
		})
	},
)
