//go:build e2e

package rpc

import (
	"context"
	"fmt"

	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/params"
)

// expectPoolContent reads the pool, which has the transaction that stays in
// it: under its sender and nonce in the content, alone in its sender's
// content, summarized in the inspection and counted in the status.
func (fixture *liveFixture) expectPoolContent(ctx context.Context) {
	node, sender, pending := fixture.node, fixture.sender, fixture.pending
	const nonce = "0"

	content := callObject(ctx, node, "txpool_content")
	gomega.Expect(content).To(gomega.HaveKey("queued"))
	gomega.Expect(content["pending"]).To(gomega.HaveKey(sender.Hex()))
	bySender := content["pending"].(testsuite.JSONObject)[sender.Hex()].(testsuite.JSONObject)
	gomega.Expect(bySender).To(gomega.HaveLen(1))
	gomega.Expect(bySender).To(gomega.HaveKey(nonce))
	tx := bySender[nonce].(testsuite.JSONObject)
	gomega.Expect(tx).To(gomega.HaveKeyWithValue("hash", pending.Hash().Hex()))
	gomega.Expect(tx).To(gomega.HaveKeyWithValue("from", sender.Hex()))
	testsuite.ExpectFields(tx, transactionFields...)
	testsuite.ExpectNullFields(tx, blockPositionFields...)

	gomega.Expect(callObject(ctx, node, "txpool_contentFrom", sender)).To(gomega.Equal(testsuite.JSONObject{
		"pending": testsuite.JSONObject{nonce: tx},
		"queued":  testsuite.JSONObject{},
	}))

	inspection := callObject(ctx, node, "txpool_inspect")
	gomega.Expect(inspection).To(gomega.HaveKey("queued"))
	gomega.Expect(inspection["pending"]).To(gomega.HaveKeyWithValue(sender.Hex(), testsuite.JSONObject{
		nonce: fmt.Sprintf("%s: %s planck + %d gas × %s planck", recipient.Hex(), pending.Value(), params.TxGas, pending.GasFeeCap()),
	}))

	status := callObject(ctx, node, "txpool_status")
	gomega.Expect(status).To(gomega.HaveKey("queued"))
	gomega.Expect(testsuite.MustSucceed(hexutil.DecodeUint64(status["pending"].(string)))).To(gomega.BeNumerically(">=", 1))
}
