package testsuite

import (
	"context"

	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

func Call[T any](ctx context.Context, node *live.Node, method string, args ...any) T {
	ginkgo.GinkgoHelper()
	var result T
	gomega.Expect(node.Execution.Client().CallContext(ctx, &result, method, args...)).To(gomega.Succeed(), "%s%v", method, args)
	return result
}
