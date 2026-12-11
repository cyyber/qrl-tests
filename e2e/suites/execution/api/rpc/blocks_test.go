//go:build e2e

package rpc

import (
	"context"
	"errors"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	qrl "github.com/theQRL/go-qrl"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
	gorpc "github.com/theQRL/go-qrl/rpc"
)

var headerFields = []string{
	"parentHash", "stateRoot", "transactionsRoot", "receiptsRoot", "logsBloom",
	"number", "gasLimit", "gasUsed", "timestamp", "extraData", "prevRandao",
	"baseFeePerGas", "withdrawalsRoot",
}

type blockTag struct {
	name    string
	arg     func() any
	number  func() *big.Int
	hash    func() common.Hash512
	pending bool
}

func namedBlock(name string, number gorpc.BlockNumber) blockTag {
	return blockTag{
		name:    name,
		arg:     func() any { return number.String() },
		number:  func() *big.Int { return big.NewInt(int64(number)) },
		pending: number == gorpc.PendingBlockNumber,
	}
}

// blockTags reads the fixture's block when a spec runs, after BeforeAll.
func (fixture *liveFixture) blockTags() []blockTag {
	return []blockTag{
		{
			name:   "the genesis block by number",
			arg:    func() any { return "0x0" },
			number: func() *big.Int { return new(big.Int) },
		},
		namedBlock("the earliest block", gorpc.EarliestBlockNumber),
		{
			name:   "a block by number",
			arg:    func() any { return hexutil.EncodeBig(fixture.block.Number) },
			number: func() *big.Int { return fixture.block.Number },
		},
		{
			name: "a block by hash",
			arg:  func() any { return fixture.block.Hash() },
			hash: func() common.Hash512 { return fixture.block.Hash() },
		},
		namedBlock("the latest block", gorpc.LatestBlockNumber),
		namedBlock("the safe block", gorpc.SafeBlockNumber),
		namedBlock("the finalized block", gorpc.FinalizedBlockNumber),
		namedBlock("the pending block", gorpc.PendingBlockNumber),
	}
}

func (fixture *liveFixture) expectBlock(ctx context.Context, tag blockTag) {
	client := fixture.node.Execution
	var (
		header *types.Header
		block  *types.Block
	)
	headerMethod, blockMethod := "qrl_getHeaderByNumber", "qrl_getBlockByNumber"
	if tag.hash != nil {
		headerMethod, blockMethod = "qrl_getHeaderByHash", "qrl_getBlockByHash"
		header = testsuite.MustSucceed(client.HeaderByHash(ctx, tag.hash()))
		block = testsuite.MustSucceed(client.BlockByHash(ctx, tag.hash()))
	} else {
		header = testsuite.MustSucceed(client.HeaderByNumber(ctx, tag.number()))
		block = testsuite.MustSucceed(client.BlockByNumber(ctx, tag.number()))
	}
	gomega.Expect(header.BaseFee).NotTo(gomega.BeNil())
	gomega.Expect(block.BaseFee()).NotTo(gomega.BeNil())
	gomega.Expect(block.Withdrawals()).NotTo(gomega.BeNil())

	raw := callObject(ctx, fixture.node, blockMethod, tag.arg(), false)
	expectHeaderFields(raw, tag.pending)
	testsuite.ExpectFields(raw, "size")
	gomega.Expect(raw["withdrawals"]).To(gomega.BeAssignableToTypeOf([]any{}))
	gomega.Expect(raw["transactions"]).To(gomega.BeAssignableToTypeOf([]any{}))
	rawHeader := callObject(ctx, fixture.node, headerMethod, tag.arg())
	expectHeaderFields(rawHeader, tag.pending)

	// A tag can move between calls, but only forward.
	if tag.hash == nil && tag.number().Sign() < 0 {
		if !tag.pending {
			rawNumber := testsuite.MustSucceed(hexutil.DecodeUint64(raw["number"].(string)))
			rawHeaderNumber := testsuite.MustSucceed(hexutil.DecodeUint64(rawHeader["number"].(string)))
			gomega.Expect(block.NumberU64()).To(gomega.BeNumerically(">=", header.Number.Uint64()))
			gomega.Expect(rawNumber).To(gomega.BeNumerically(">=", block.NumberU64()))
			gomega.Expect(rawHeaderNumber).To(gomega.BeNumerically(">=", rawNumber))
		}
		return
	}
	// A hash or a block number names one block.
	if tag.hash != nil {
		gomega.Expect(header.Hash()).To(gomega.Equal(tag.hash()))
	} else {
		gomega.Expect(header.Number.Uint64()).To(gomega.Equal(tag.number().Uint64()))
	}
	hash := header.Hash()
	gomega.Expect(block.Hash()).To(gomega.Equal(hash))
	gomega.Expect(raw).To(gomega.HaveKeyWithValue("hash", hash.Hex()))
	gomega.Expect(rawHeader).To(gomega.HaveKeyWithValue("hash", hash.Hex()))
}

func (fixture *liveFixture) expectBlockTagOrder(ctx context.Context) {
	client := fixture.node.Execution
	number := func(tag gorpc.BlockNumber) uint64 {
		ginkgo.GinkgoHelper()
		return testsuite.MustSucceed(client.HeaderByNumber(ctx, big.NewInt(int64(tag)))).Number.Uint64()
	}
	// Each one only moves forward, so reading the older ones first keeps the order.
	finalized := number(gorpc.FinalizedBlockNumber)
	safe := number(gorpc.SafeBlockNumber)
	head := testsuite.MustSucceed(client.BlockNumber(ctx))
	latest := number(gorpc.LatestBlockNumber)
	gomega.Expect(finalized).To(gomega.BeNumerically(">=", 1))
	gomega.Expect(safe).To(gomega.BeNumerically(">=", finalized))
	gomega.Expect(head).To(gomega.BeNumerically(">=", safe))
	gomega.Expect(latest).To(gomega.BeNumerically(">=", head))
}

func (fixture *liveFixture) expectBlockPastHead(ctx context.Context) {
	client := fixture.node.Execution
	past := new(big.Int).SetUint64(testsuite.MustSucceed(client.BlockNumber(ctx)) + 1_000_000)
	_, err := client.HeaderByNumber(ctx, past)
	gomega.Expect(err).To(gomega.MatchError(qrl.NotFound))
	_, err = client.BlockByNumber(ctx, past)
	gomega.Expect(err).To(gomega.MatchError(qrl.NotFound))
	gomega.Expect(testsuite.Call[any](ctx, fixture.node, "qrl_getHeaderByNumber", hexutil.EncodeBig(past))).To(gomega.BeNil())
}

func (fixture *liveFixture) expectUnknownBlock(ctx context.Context) {
	client := fixture.node.Execution
	unknown := common.BytesToHash512([]byte("rpc e2e unknown block"))
	_, err := client.HeaderByHash(ctx, unknown)
	gomega.Expect(err).To(gomega.MatchError(qrl.NotFound))
	_, err = client.BlockByHash(ctx, unknown)
	gomega.Expect(err).To(gomega.MatchError(qrl.NotFound))
	gomega.Expect(testsuite.Call[any](ctx, fixture.node, "qrl_getHeaderByHash", unknown)).To(gomega.BeNil())
}

func (fixture *liveFixture) expectInvalidBlockArgument(ctx context.Context) {
	for _, arg := range []string{"bogus", "0x8000000000000000"} {
		var result any
		err := fixture.node.Execution.Client().CallContext(ctx, &result, "qrl_getBlockByNumber", arg, false)
		var rpcErr gorpc.Error
		gomega.Expect(errors.As(err, &rpcErr)).To(gomega.BeTrue(), "qrl_getBlockByNumber(%s) returned %v", arg, err)
		gomega.Expect(rpcErr.ErrorCode()).To(gomega.Equal(-32602), "qrl_getBlockByNumber(%s)", arg)
	}
}

func expectHeaderFields(raw testsuite.JSONObject, pending bool) {
	ginkgo.GinkgoHelper()
	testsuite.ExpectFields(raw, headerFields...)
	if pending {
		testsuite.ExpectNullFields(raw, "hash", "miner")
	} else {
		testsuite.ExpectFields(raw, "hash", "miner")
	}
}
