//go:build e2e

package graphql

import (
	"fmt"
	"slices"

	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

func (fixture *liveFixture) expectFilteredLogs(ctx ginkgo.SpecContext) {
	from, to := fixture.deployReceipt.BlockNumber, fixture.storeReceipt.BlockNumber
	logs := call[[]any](ctx, fixture, "qrl_getLogs", object{
		"fromBlock": fmt.Sprintf("%#x", from), "toBlock": fmt.Sprintf("%#x", to), "address": fixture.emitter,
	})
	gomega.Expect(logs).To(gomega.HaveLen(3))
	all := wantLogs(logs)
	deployed, stored, dynamic := all[0], all[1], all[2]
	topic := func(log any, index int) any { return log.(object)["topics"].([]any)[index] }

	for _, test := range []struct {
		filter string
		want   []any
	}{
		{``, all},
		{fmt.Sprintf(`topics: [["%s"]]`, topic(stored, 0)), []any{stored}},
		{fmt.Sprintf(`topics: [["%s", "%s"]]`, topic(deployed, 0), topic(dynamic, 0)), []any{deployed, dynamic}},
		{fmt.Sprintf(`topics: [[], ["%s"]]`, topic(stored, 1)), []any{stored}},
		{fmt.Sprintf(`topics: [["%s"], ["%s"]]`, topic(dynamic, 0), topic(stored, 1)), []any{}},
	} {
		filter := fmt.Sprintf(`addresses: ["%s"] %s`, fixture.emitter.Hex(), test.filter)
		data := fixture.query(ctx, `{
			logs(filter: {fromBlock: %d, toBlock: %d, %s}) { %s }
			block(number: %[2]d) { logs(filter: {%[3]s}) { %[4]s } }
		}`, from, to, filter, logFields)
		gomega.Expect(data["logs"]).To(gomega.Equal(test.want), filter)

		inBlock := slices.DeleteFunc(slices.Clone(test.want), func(log any) bool {
			return log.(object)["transaction"].(object)["hash"] != fixture.storeReceipt.TxHash.Hex()
		})
		gomega.Expect(data["block"]).To(gomega.Equal(object{"logs": inBlock}), filter)
	}
}

func (fixture *liveFixture) expectNoLogsOfAnotherAddress(ctx ginkgo.SpecContext) {
	data := fixture.query(ctx, `{ logs(filter: {fromBlock: 0, addresses: ["%s"]}) { %s } }`, recipient.Hex(), logFields)
	gomega.Expect(data["logs"]).To(gomega.BeEmpty())
}
