//go:build e2e

package rpc

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	gomega "github.com/onsi/gomega"
)

func (fixture *liveFixture) expectGasPriceAndPeers(ctx context.Context) {
	tip := testsuite.MustSucceed(fixture.node.Execution.SuggestGasTipCap(ctx))
	gomega.Expect(testsuite.MustSucceed(fixture.node.Execution.SuggestGasPrice(ctx)).Cmp(tip)).To(gomega.Equal(1))
	_, err := fixture.node.Execution.PeerCount(ctx)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
}

// expectFeeHistory reads a fee history ending at last, which has the base fee
// of every block and of the next one.
func (fixture *liveFixture) expectFeeHistory(ctx context.Context, last *big.Int) {
	const blocks = 4
	history := testsuite.MustSucceed(fixture.node.Execution.FeeHistory(ctx, blocks, last, []float64{50}))
	gomega.Expect(history.BaseFee).To(gomega.HaveLen(blocks + 1))
	for _, fee := range history.BaseFee {
		gomega.Expect(fee).NotTo(gomega.BeNil())
		gomega.Expect(fee.Sign()).To(gomega.Equal(1))
	}
}
