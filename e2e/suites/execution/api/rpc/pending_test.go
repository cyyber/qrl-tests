//go:build e2e

package rpc

import (
	"context"
	"math/big"
	"slices"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/params"
	gorpc "github.com/theQRL/go-qrl/rpc"
)

// The pending block, which go-qrl caches for up to 2 seconds, has a
// transaction until a block includes it, often within a slot. The suite polls
// for it often and for several slots.
const (
	pendingBlockSlots   = 8
	pendingBlockPolling = 250 * time.Millisecond
)

var recipient = common.BytesToAddress([]byte("rpc e2e recipient"))

// sendTransfer sends one planck from the shared wallet to the recipient.
func (fixture *liveFixture) sendTransfer(ctx context.Context) (*types.Transaction, error) {
	node := fixture.node
	head, err := node.Execution.HeaderByNumber(ctx, nil)
	if err != nil {
		return nil, err
	}
	tip, err := node.Execution.SuggestGasTipCap(ctx)
	if err != nil {
		return nil, err
	}
	nonce, err := node.Execution.PendingNonceAt(ctx, node.Address)
	if err != nil {
		return nil, err
	}
	tx, err := types.SignNewTx(node.Wallet, types.NewZondSigner(node.ChainID), &types.DynamicFeeTx{
		ChainID:   node.ChainID,
		Nonce:     nonce,
		GasTipCap: tip,
		// Room for the base fee to double.
		GasFeeCap: new(big.Int).Add(new(big.Int).Mul(head.BaseFee, big.NewInt(2)), tip),
		Gas:       params.TxGas,
		To:        &recipient,
		Value:     big.NewInt(1),
	})
	if err != nil {
		return nil, err
	}
	return tx, node.Execution.SendTransaction(ctx, tx)
}

// whilePending sends transfers with send until read passes for one of them.
// A transfer is pending from when the pool has it until a block includes it,
// so read can come too late for one: another is sent once a block has the
// last.
func (fixture *liveFixture) whilePending(ctx context.Context, send func() (*types.Transaction, error), read func(g gomega.Gomega, sent *types.Transaction)) {
	ginkgo.GinkgoHelper()
	node := fixture.node
	var sent *types.Transaction
	gomega.Eventually(func(g gomega.Gomega) {
		if sent != nil {
			if _, err := node.Execution.TransactionReceipt(ctx, sent.Hash()); err == nil {
				sent = nil
			}
		}
		if sent == nil {
			tx, err := send()
			g.Expect(err).NotTo(gomega.HaveOccurred())
			sent = tx
		}
		read(g, sent)
	}).WithContext(ctx).
		WithTimeout(pendingBlockSlots * fixture.chain.SlotDuration).
		WithPolling(pendingBlockPolling).
		Should(gomega.Succeed())
}

// expectPendingBlock reads the pending block while it has a transfer of the
// shared wallet, as qrlclient decodes it and as the API returns it.
func (fixture *liveFixture) expectPendingBlock(ctx context.Context) {
	node := fixture.node
	var (
		block *types.Block
		index int
		raw   testsuite.JSONObject
		rawTx testsuite.JSONObject
	)
	fixture.whilePending(ctx, func() (*types.Transaction, error) { return fixture.sendTransfer(ctx) }, func(g gomega.Gomega, sent *types.Transaction) {
		var err error
		block, err = node.Execution.BlockByNumber(ctx, big.NewInt(int64(gorpc.PendingBlockNumber)))
		g.Expect(err).NotTo(gomega.HaveOccurred())
		index = slices.IndexFunc(block.Transactions(), func(tx *types.Transaction) bool { return tx.Hash() == sent.Hash() })
		g.Expect(index).To(gomega.BeNumerically(">=", 0), "the pending block does not have transaction %s", sent.Hash())

		count, err := node.Execution.PendingTransactionCount(ctx)
		g.Expect(err).NotTo(gomega.HaveOccurred())
		g.Expect(count).To(gomega.Equal(uint(len(block.Transactions()))), "transactions of the pending block")

		raw, rawTx = nil, nil
		g.Expect(node.Execution.Client().CallContext(ctx, &raw, "qrl_getBlockByNumber", gorpc.PendingBlockNumber.String(), true)).To(gomega.Succeed())
		for _, tx := range raw["transactions"].([]any) {
			if fields := tx.(testsuite.JSONObject); fields["hash"] == sent.Hash().Hex() {
				rawTx = fields
			}
		}
		g.Expect(rawTx).NotTo(gomega.BeNil(), "the raw pending block does not have transaction %s", sent.Hash())
	})

	// The pending block is not in the database, so the node cannot answer
	// for its hash: the sender is the one qrlclient kept from the block,
	// under the hash it computed for it.
	sender, err := node.Execution.TransactionSender(ctx, block.Transactions()[index], block.Hash(), uint(index))
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(sender).To(gomega.Equal(node.Address))

	expectHeaderFields(raw, true)
	testsuite.ExpectFields(rawTx, transactionFields...)
	gomega.Expect(rawTx).To(gomega.HaveKeyWithValue("from", node.Address.Hex()))
}
