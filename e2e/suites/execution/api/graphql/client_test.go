//go:build e2e

package graphql

import (
	"context"
	"fmt"

	"github.com/cyyber/qrl-tests/e2e/internal/graphql"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
)

// object is a JSON object.
type object = map[string]any

func (fixture *liveFixture) query(ctx context.Context, format string, args ...any) object {
	ginkgo.GinkgoHelper()
	return testsuite.MustSucceed(graphql.Query(ctx, fixture.url, fmt.Sprintf(format, args...)))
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
	return object{"address": address}
}

func encode(tx *types.Transaction) string {
	ginkgo.GinkgoHelper()
	return hexutil.Encode(testsuite.MustSucceed(tx.MarshalBinary()))
}
