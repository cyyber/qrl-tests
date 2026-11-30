// Package lanes defines the live E2E execution matrix.
package lanes

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/cyyber/qrl-tests/devnet"
)

type Lane struct {
	Name    string
	Profile devnet.Profile
	Suites  []SuiteID
	Timeout time.Duration

	RestartsServices bool
}

type SuiteID string

const (
	suiteExecutionABI                    SuiteID = "execution-abi"
	suiteExecutionConsole                SuiteID = "execution-console"
	suiteExecutionTxpool                 SuiteID = "execution-txpool"
	suiteExecutionAPIRPC                 SuiteID = "execution-api-rpc"
	suiteExecutionAPIGraphQL             SuiteID = "execution-api-graphql"
	suiteExecutionAPIParity              SuiteID = "execution-api-parity"
	suiteConsensusStakingAutomated       SuiteID = "consensus-staking-automated"
	suiteConsensusStakingOperator        SuiteID = "consensus-staking-operator"
	suiteConsensusPenalties              SuiteID = "consensus-penalties"
	suiteConsensusSlashingDoubleVote     SuiteID = "consensus-slashing-double-vote"
	suiteConsensusSlashingDoubleProposal SuiteID = "consensus-slashing-double-proposal"
	suiteConsensusInactivityLeak         SuiteID = "consensus-inactivity-leak"
	suiteResilienceNetworkRestart        SuiteID = "resilience-network-restart"
	suiteSyncGenesis                     SuiteID = "sync-genesis"
	suiteSyncCheckpoint                  SuiteID = "sync-checkpoint"
	suiteLimitsFullBlocks                SuiteID = "limits-full-blocks"
)

var suitePackages = map[SuiteID]string{
	suiteExecutionABI:                    "./e2e/suites/execution/abi",
	suiteExecutionConsole:                "./e2e/suites/execution/console",
	suiteExecutionTxpool:                 "./e2e/suites/execution/txpool",
	suiteExecutionAPIRPC:                 "./e2e/suites/execution/api/rpc",
	suiteExecutionAPIGraphQL:             "./e2e/suites/execution/api/graphql",
	suiteExecutionAPIParity:              "./e2e/suites/execution/api/parity",
	suiteConsensusStakingAutomated:       "./e2e/suites/consensus/staking/automated",
	suiteConsensusStakingOperator:        "./e2e/suites/consensus/staking/operator",
	suiteConsensusPenalties:              "./e2e/suites/consensus/penalties",
	suiteConsensusSlashingDoubleVote:     "./e2e/suites/consensus/slashing/doublevote",
	suiteConsensusSlashingDoubleProposal: "./e2e/suites/consensus/slashing/doubleproposal",
	suiteConsensusInactivityLeak:         "./e2e/suites/consensus/inactivityleak",
	suiteResilienceNetworkRestart:        "./e2e/suites/resilience/networkrestart",
	suiteSyncGenesis:                     "./e2e/suites/sync/genesis",
	suiteSyncCheckpoint:                  "./e2e/suites/sync/checkpoint",
	suiteLimitsFullBlocks:                "./e2e/suites/limits/fullblocks",
}

var registry = []Lane{
	{
		Name:    "execution",
		Profile: devnet.ProfileSingle,
		Suites:  []SuiteID{suiteExecutionABI, suiteExecutionConsole, suiteExecutionTxpool, suiteExecutionAPIRPC, suiteExecutionAPIGraphQL, suiteExecutionAPIParity},
		Timeout: 20 * time.Minute,
	},
	{
		// On the single profile a voting period is 512 five-second slots, so
		// the deposit counts after about 65 minutes, before activation,
		// attestation and exit.
		Name:    "consensus-staking-automated",
		Profile: devnet.ProfileSingle,
		Suites:  []SuiteID{suiteConsensusStakingAutomated},
		Timeout: 95 * time.Minute,
	},
	{
		// The deposit counts after about 65 minutes on the single profile,
		// before activation, attestation and exit.
		Name:    "consensus-staking-operator",
		Profile: devnet.ProfileSingle,
		Suites:  []SuiteID{suiteConsensusStakingOperator},
		Timeout: 95 * time.Minute,
	},
	{
		Name:    "consensus-penalties",
		Profile: devnet.ProfileSpareValidator,
		Suites:  []SuiteID{suiteConsensusPenalties},
		Timeout: 30 * time.Minute,
	},
	{
		Name:    "consensus-slashing-double-vote",
		Profile: devnet.ProfileDuplicateValidator,
		Suites:  []SuiteID{suiteConsensusSlashingDoubleVote},
		Timeout: 40 * time.Minute,
	},
	{
		Name:    "consensus-slashing-double-proposal",
		Profile: devnet.ProfileDoubleProposal,
		Suites:  []SuiteID{suiteConsensusSlashingDoubleProposal},
		Timeout: 30 * time.Minute,
	},
	{
		Name:    "consensus-inactivity-leak",
		Profile: devnet.ProfileInactivityLeak,
		Suites:  []SuiteID{suiteConsensusInactivityLeak},
		Timeout: 90 * time.Minute,
	},
	{
		// Finality, the outage and finality again take about a dozen
		// 40-second epochs.
		Name:             "resilience-network-restart",
		Profile:          devnet.ProfileAnchored,
		Suites:           []SuiteID{suiteResilienceNetworkRestart},
		Timeout:          30 * time.Minute,
		RestartsServices: true,
	},
	{
		Name:    "sync",
		Profile: devnet.ProfileSingle,
		Suites:  []SuiteID{suiteSyncGenesis, suiteSyncCheckpoint},
		Timeout: 60 * time.Minute,
	},
	{
		// Full blocks, on slots long enough for a full block to count as on
		// time.
		Name:    "limits-full-blocks",
		Profile: devnet.ProfileSixSecondSlots,
		Suites:  []SuiteID{suiteLimitsFullBlocks},
		Timeout: 25 * time.Minute,
	},
}

func (id SuiteID) Package() string {
	return suitePackages[id]
}

func All() []Lane {
	return slices.Clone(registry)
}

// WithSuites returns the lane narrowed to the named suites; nil keeps them all.
func (lane Lane) WithSuites(names []string) (Lane, error) {
	if len(names) == 0 {
		return lane, nil
	}

	requested := make([]SuiteID, 0, len(names))
	for _, name := range names {
		id := SuiteID(strings.TrimSpace(name))
		if _, exists := suitePackages[id]; !exists {
			return Lane{}, fmt.Errorf("unknown E2E suite %q", name)
		}
		if !slices.Contains(lane.Suites, id) {
			return Lane{}, fmt.Errorf("suite %q is not available in lane %q", name, lane.Name)
		}
		if !slices.Contains(requested, id) {
			requested = append(requested, id)
		}
	}

	// Filter the lane's own list so the selection keeps the registered
	// execution order regardless of flag order.
	selected := make([]SuiteID, 0, len(requested))
	for _, id := range lane.Suites {
		if slices.Contains(requested, id) {
			selected = append(selected, id)
		}
	}
	lane.Suites = selected
	return lane, nil
}

func (lane Lane) Packages() []string {
	result := make([]string, len(lane.Suites))
	for index, id := range lane.Suites {
		result[index] = id.Package()
	}
	return result
}

func (lane Lane) NeedsExecutionImage() bool {
	return slices.Contains(lane.Suites, suiteExecutionConsole) ||
		slices.Contains(lane.Suites, suiteSyncGenesis) ||
		slices.Contains(lane.Suites, suiteSyncCheckpoint) ||
		slices.Contains(lane.Suites, suiteLimitsFullBlocks)
}

func (lane Lane) NeedsConsensusImage() bool {
	return slices.Contains(lane.Suites, suiteSyncGenesis) ||
		slices.Contains(lane.Suites, suiteSyncCheckpoint)
}

func (lane Lane) NeedsValidatorImage() bool {
	return slices.Contains(lane.Suites, suiteConsensusStakingAutomated) ||
		slices.Contains(lane.Suites, suiteConsensusStakingOperator) ||
		slices.Contains(lane.Suites, suiteConsensusPenalties) ||
		slices.Contains(lane.Suites, suiteConsensusSlashingDoubleVote) ||
		slices.Contains(lane.Suites, suiteConsensusSlashingDoubleProposal) ||
		slices.Contains(lane.Suites, suiteConsensusInactivityLeak)
}

func (lane Lane) NeedsQrysmAlltoolsImage() bool {
	return slices.Contains(lane.Suites, suiteConsensusStakingOperator) ||
		slices.Contains(lane.Suites, suiteConsensusPenalties) ||
		slices.Contains(lane.Suites, suiteConsensusSlashingDoubleVote) ||
		slices.Contains(lane.Suites, suiteConsensusSlashingDoubleProposal) ||
		slices.Contains(lane.Suites, suiteConsensusInactivityLeak)
}

func RegisteredSuites() []SuiteID {
	return slices.Sorted(maps.Keys(suitePackages))
}

func Named(name string) (Lane, error) {
	for _, lane := range registry {
		if lane.Name == name {
			return lane, nil
		}
	}
	return Lane{}, fmt.Errorf("unknown E2E lane %q", name)
}
