//go:build e2e

package rpc

import (
	"context"
	"strconv"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common/hexutil"
)

// The beacon node's deposit chain and network IDs name the execution chain
// it follows, so they come from outside the execution client.
func (fixture *liveFixture) expectChainAndNetwork(ctx context.Context) {
	spec := testsuite.MustSucceed(fixture.node.Beacon.Spec(ctx))
	chainID := testsuite.MustSucceed(spec.Uint("DEPOSIT_CHAIN_ID"))
	networkID := testsuite.MustSucceed(spec.Uint("DEPOSIT_NETWORK_ID"))

	gomega.Expect(testsuite.Call[*hexutil.Big](ctx, fixture.node, "qrl_chainId").ToInt().Uint64()).To(gomega.Equal(chainID))
	gomega.Expect(testsuite.Call[string](ctx, fixture.node, "net_version")).To(gomega.Equal(strconv.FormatUint(networkID, 10)))
}

func (fixture *liveFixture) expectClientAndSync(ctx context.Context) {
	gomega.Expect(testsuite.Call[string](ctx, fixture.node, "web3_clientVersion")).To(gomega.HavePrefix("Gqrl/"))
	gomega.Expect(testsuite.Call[any](ctx, fixture.node, "qrl_syncing")).To(gomega.BeFalse())
}
