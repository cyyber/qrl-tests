//go:build e2e

package graphql

import (
	"context"
	"fmt"

	"github.com/cyyber/qrl-tests/e2e/internal/graphql"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
)

// object is a JSON object.
type object = map[string]any

func (fixture *liveFixture) query(ctx context.Context, format string, args ...any) object {
	ginkgo.GinkgoHelper()
	return testsuite.MustSucceed(graphql.Query(ctx, fixture.url, fmt.Sprintf(format, args...)))
}
