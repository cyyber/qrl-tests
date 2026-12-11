//go:build e2e

package rpc

import (
	"context"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	"github.com/cyyber/qrl-tests/e2e/suites/execution/abi/contracts"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	qrl "github.com/theQRL/go-qrl"
	"github.com/theQRL/go-qrl/accounts/abi/bind"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/params"
)

func (fixture *liveFixture) deployEmitter(ctx context.Context) {
	ginkgo.GinkgoHelper()
	auth := testsuite.MustSucceed(bind.NewKeyedTransactorWithChainID(fixture.node.Wallet, fixture.node.ChainID))
	auth.Context = ctx
	emitter, deployment, _, err := contracts.DeployEventEmitter(auth, fixture.node.Execution,
		big.NewInt(1), "rpc", []byte("deployed"),
		contracts.EventEmitterRecord{Amount: big.NewInt(2), Recipient: fixture.node.Address, Tag: [64]byte{3}},
		[]uint16{4, 5})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	testsuite.MustSucceed(bind.WaitDeployed(ctx, fixture.node.Execution, deployment))
	fixture.emitter = emitter
}

// expectPendingState reads the pending state of the account whose
// transaction stays in the pool, and of a contract. No block includes the
// transaction, so the pending state is the latest one, but the pending nonce
// counts it.
func (fixture *liveFixture) expectPendingState(ctx context.Context) {
	client, sender, contract := fixture.node.Execution, fixture.sender, fixture.emitter
	gomega.Expect(client.NonceAt(ctx, sender, nil)).To(gomega.BeZero())
	gomega.Expect(client.PendingNonceAt(ctx, sender)).To(gomega.Equal(uint64(1)))

	balance := testsuite.MustSucceed(client.BalanceAt(ctx, sender, nil))
	gomega.Expect(balance).To(gomega.Equal(big.NewInt(params.Quanta)))
	gomega.Expect(client.PendingBalanceAt(ctx, sender)).To(gomega.Equal(balance))

	code := testsuite.MustSucceed(client.CodeAt(ctx, contract, nil))
	gomega.Expect(code).NotTo(gomega.BeEmpty())
	gomega.Expect(client.PendingCodeAt(ctx, contract)).To(gomega.Equal(code))

	slot := common.StorageKey{}
	value := testsuite.MustSucceed(client.StorageAt(ctx, contract, slot, nil))
	gomega.Expect(client.PendingStorageAt(ctx, contract, slot)).To(gomega.Equal(value))
}

// expectCalls calls EventEmitter's addViaLibrary, which calls into the library
// it links, at the latest block, at that block's hash and in the pending
// state.
func (fixture *liveFixture) expectCalls(ctx context.Context) {
	client := fixture.node.Execution
	parsed := testsuite.MustSucceed(contracts.EventEmitterMetaData.GetAbi())
	call := qrl.CallMsg{
		From: fixture.node.Address,
		To:   &fixture.emitter,
		Data: testsuite.MustSucceed(parsed.Pack("addViaLibrary", big.NewInt(41))),
	}
	head := testsuite.MustSucceed(client.HeaderByNumber(ctx, nil))

	latest := testsuite.MustSucceed(client.CallContract(ctx, call, nil))
	gomega.Expect(testsuite.MustSucceed(parsed.Unpack("addViaLibrary", latest))).To(gomega.Equal([]any{big.NewInt(42)}))
	gomega.Expect(client.CallContractAtHash(ctx, call, head.Hash())).To(gomega.Equal(latest))
	gomega.Expect(client.PendingCallContract(ctx, call)).To(gomega.Equal(latest))
}
