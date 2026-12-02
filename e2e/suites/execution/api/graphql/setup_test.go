//go:build e2e

package graphql

import (
	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/theQRL/go-qrl/core/types"
)

// What the suite put on chain before its specs.
var (
	node *live.Node
	url  string

	receipt *types.Receipt
)
