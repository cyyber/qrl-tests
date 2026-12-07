package console

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/theQRL/go-qrl/accounts/abi"
	"github.com/theQRL/go-qrl/accounts/abi/bind"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/crypto"
)

const storeLabel = "indexed dynamic label"

type deploymentParameters struct {
	Sender         string          `json:"sender"`
	TxHash         string          `json:"txHash"`
	RawTransaction string          `json:"rawTransaction"`
	ABI            json.RawMessage `json:"abi"`
}

// contractParameters carry the Deployed event topic: the console's web3.sha3
// is Keccak-256, while event topics are Keccak-512.
type contractParameters struct {
	deploymentParameters
	DeployedTopic string `json:"deployedTopic"`
}

// eventParameters carry the indexed dynamic topics as Keccak-512 hashes, which
// the console cannot compute.
type eventParameters struct {
	deploymentParameters
	StoreData    string `json:"storeData"`
	StoreValue   string `json:"storeValue"`
	StoreLabel   string `json:"storeLabel"`
	StorePayload string `json:"storePayload"`
	LabelTopic   string `json:"labelTopic"`
	PayloadTopic string `json:"payloadTopic"`
}

type constructorArguments struct {
	amount    *big.Int
	recipient common.Address
	tag       [33]byte
	payload   []byte
}

func (arguments constructorArguments) abiValues() []any {
	return []any{arguments.amount, arguments.recipient, arguments.tag, arguments.payload}
}

func newDeploymentTransactor(ctx context.Context, node *live.Node) (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(node.Wallet, node.ChainID)
	if err != nil {
		return nil, fmt.Errorf("create console transactor: %w", err)
	}
	auth.Context = ctx
	auth.NoSend = true
	return auth, nil
}

func prepareRawDeployment(
	auth *bind.TransactOpts,
	backend bind.ContractBackend,
	contractABI abi.ABI,
	abiJSON, bytecode []byte,
	arguments ...any,
) (deploymentParameters, error) {
	_, transaction, _, err := bind.DeployContract(
		auth,
		contractABI,
		bytecode,
		backend,
		arguments...,
	)
	if err != nil {
		return deploymentParameters{}, fmt.Errorf("prepare raw deployment transaction: %w", err)
	}
	rawTransaction, err := transaction.MarshalBinary()
	if err != nil {
		return deploymentParameters{}, fmt.Errorf("encode raw deployment transaction: %w", err)
	}
	return deploymentParameters{
		Sender:         auth.From.Hex(),
		TxHash:         transaction.Hash().Hex(),
		RawTransaction: hexutil.Encode(rawTransaction),
		ABI:            abiJSON,
	}, nil
}

func prepareConsoleProbeDeployment(
	ctx context.Context,
	node *live.Node,
	abiJSON, bytecode []byte,
) (deploymentParameters, abi.ABI, error) {
	contractABI, err := abi.JSON(bytes.NewReader(abiJSON))
	if err != nil {
		return deploymentParameters{}, abi.ABI{}, fmt.Errorf("parse contract ABI: %w", err)
	}
	auth, err := newDeploymentTransactor(ctx, node)
	if err != nil {
		return deploymentParameters{}, abi.ABI{}, err
	}
	arguments := constructorArguments{
		amount:    new(big.Int),
		recipient: auth.From,
		payload:   []byte{},
	}

	deployment, err := prepareRawDeployment(
		auth,
		node.Execution,
		contractABI,
		abiJSON,
		bytecode,
		arguments.abiValues()...,
	)
	if err != nil {
		return deploymentParameters{}, abi.ABI{}, err
	}
	return deployment, contractABI, nil
}

func prepareContractParameters(
	ctx context.Context,
	node *live.Node,
	abiJSON, bytecode []byte,
) ([]byte, error) {
	deployment, contractABI, err := prepareConsoleProbeDeployment(ctx, node, abiJSON, bytecode)
	if err != nil {
		return nil, err
	}
	return json.Marshal(contractParameters{
		deploymentParameters: deployment,
		DeployedTopic:        common.Hash512ToLogTopic(contractABI.Events["Deployed"].ID).Hex(),
	})
}

func prepareEventParameters(
	ctx context.Context,
	node *live.Node,
	abiJSON, bytecode []byte,
) ([]byte, error) {
	deployment, contractABI, err := prepareConsoleProbeDeployment(ctx, node, abiJSON, bytecode)
	if err != nil {
		return nil, err
	}
	storeValue := fullWidthVM64Value()
	storePayload := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}
	storeData, err := contractABI.Pack("store", storeValue, storeLabel, storePayload)
	if err != nil {
		return nil, fmt.Errorf("pack store call: %w", err)
	}
	parameters := eventParameters{
		deploymentParameters: deployment,
		StoreData:            hexutil.Encode(storeData),
		StoreValue:           storeValue.String(),
		StoreLabel:           storeLabel,
		StorePayload:         hexutil.Encode(storePayload),
		LabelTopic:           crypto.Keccak512Hash([]byte(storeLabel)).Hex(),
		PayloadTopic:         crypto.Keccak512Hash(storePayload).Hex(),
	}
	return json.Marshal(parameters)
}

func fullWidthVM64Value() *big.Int {
	return new(big.Int).SetBit(big.NewInt(0x1234), 511, 1)
}
