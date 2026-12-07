// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

	qrl "github.com/theQRL/go-qrl"
	"github.com/theQRL/go-qrl/accounts/abi"
	"github.com/theQRL/go-qrl/accounts/abi/bind"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = qrl.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// EventEmitterBoundaryEdges is an auto generated low-level Go binding around an user-defined struct.
type EventEmitterBoundaryEdges struct {
	Unsigned248  *big.Int
	Signed248    *big.Int
	Unsigned256  *big.Int
	Signed256    *big.Int
	Unsigned264  *big.Int
	Signed264    *big.Int
	Unsigned504  *big.Int
	Signed504    *big.Int
	Unsigned512  *big.Int
	Signed512    *big.Int
	Bytes31Value [31]byte
	Bytes32Value [32]byte
	Bytes33Value [33]byte
	Bytes63Value [63]byte
	Bytes64Value [64]byte
}

// EventEmitterDynamicRecord is an auto generated low-level Go binding around an user-defined struct.
type EventEmitterDynamicRecord struct {
	Amount  *big.Int
	Note    string
	Payload []byte
	Values  [][]uint16
}

// EventEmitterFunctionRecord is an auto generated low-level Go binding around an user-defined struct.
type EventEmitterFunctionRecord struct {
	Callback [68]byte
	Note     string
}

// EventEmitterNestedRecord is an auto generated low-level Go binding around an user-defined struct.
type EventEmitterNestedRecord struct {
	FixedRecord   EventEmitterRecord
	DynamicRecord EventEmitterDynamicRecord
	Extra         []byte
}

// EventEmitterRecord is an auto generated low-level Go binding around an user-defined struct.
type EventEmitterRecord struct {
	Amount    *big.Int
	Recipient common.Address
	Tag       [64]byte
}

// EventEmitterMetaData contains all meta data concerning the EventEmitter contract.
var EventEmitterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"initial\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.Record\",\"name\":\"record\",\"type\":\"tuple\"},{\"internalType\":\"uint16[]\",\"name\":\"numbers\",\"type\":\"uint16[]\"}],\"stateMutability\":\"payable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"code\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.Record\",\"name\":\"record\",\"type\":\"tuple\"},{\"internalType\":\"uint16[][]\",\"name\":\"nested\",\"type\":\"uint16[][]\"}],\"name\":\"ComplexFailure\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Halted\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"indexed\":false,\"internalType\":\"structEventEmitter.DynamicRecord\",\"name\":\"record\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint16[3]\",\"name\":\"fixedNumbers\",\"type\":\"uint16[3]\"},{\"indexed\":false,\"internalType\":\"string[2]\",\"name\":\"fixedStrings\",\"type\":\"string[2]\"},{\"indexed\":false,\"internalType\":\"uint16[][2]\",\"name\":\"mixed\",\"type\":\"uint16[][2]\"}],\"name\":\"Composite\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"indexed\":false,\"internalType\":\"structEventEmitter.Record\",\"name\":\"record\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint16[]\",\"name\":\"numbers\",\"type\":\"uint16[]\"}],\"name\":\"Deployed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"indexed\":true,\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"}],\"name\":\"Dynamic\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"}],\"name\":\"FallbackCalled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"indexedCallback\",\"type\":\"function\"},{\"indexed\":false,\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"callback\",\"type\":\"function\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"result\",\"type\":\"uint512\"}],\"name\":\"FunctionObserved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"flag\",\"type\":\"bool\"},{\"indexed\":true,\"internalType\":\"bytes5\",\"name\":\"code\",\"type\":\"bytes5\"},{\"indexed\":true,\"internalType\":\"int16\",\"name\":\"delta\",\"type\":\"int16\"}],\"name\":\"IndexedScalars\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint16\",\"name\":\"marker\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"}],\"name\":\"Paid\",\"type\":\"event\"},{\"anonymous\":true,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint16\",\"name\":\"marker\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"}],\"name\":\"Pinged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"}],\"name\":\"Received\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"indexed\":true,\"internalType\":\"structEventEmitter.Record\",\"name\":\"record\",\"type\":\"tuple\"}],\"name\":\"RecordSeen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"indexed\":true,\"internalType\":\"int512\",\"name\":\"delta\",\"type\":\"int512\"},{\"indexed\":false,\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"Stored\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"value\",\"type\":\"uint16\"}],\"name\":\"Transformed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"name\":\"Transformed\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"}],\"name\":\"addViaLibrary\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"int512\",\"name\":\"delta\",\"type\":\"int512\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"echo\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"},{\"internalType\":\"int512\",\"name\":\"\",\"type\":\"int512\"},{\"internalType\":\"bytes64\",\"name\":\"\",\"type\":\"bytes64\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"smallUnsigned\",\"type\":\"uint8\"},{\"internalType\":\"int8\",\"name\":\"smallSigned\",\"type\":\"int8\"},{\"internalType\":\"uint256\",\"name\":\"wideUnsigned\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"wideSigned\",\"type\":\"int256\"},{\"internalType\":\"bytes5\",\"name\":\"shortBytes\",\"type\":\"bytes5\"},{\"internalType\":\"uint16[3]\",\"name\":\"fixedNumbers\",\"type\":\"uint16[3]\"},{\"internalType\":\"string[2]\",\"name\":\"fixedStrings\",\"type\":\"string[2]\"},{\"internalType\":\"uint16[][2]\",\"name\":\"mixed\",\"type\":\"uint16[][2]\"}],\"name\":\"echoBoundaries\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"},{\"internalType\":\"int8\",\"name\":\"\",\"type\":\"int8\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"},{\"internalType\":\"bytes5\",\"name\":\"\",\"type\":\"bytes5\"},{\"internalType\":\"uint16[3]\",\"name\":\"\",\"type\":\"uint16[3]\"},{\"internalType\":\"string[2]\",\"name\":\"\",\"type\":\"string[2]\"},{\"internalType\":\"uint16[][2]\",\"name\":\"\",\"type\":\"uint16[][2]\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint248\",\"name\":\"unsigned248\",\"type\":\"uint248\"},{\"internalType\":\"int248\",\"name\":\"signed248\",\"type\":\"int248\"},{\"internalType\":\"uint256\",\"name\":\"unsigned256\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"signed256\",\"type\":\"int256\"},{\"internalType\":\"uint264\",\"name\":\"unsigned264\",\"type\":\"uint264\"},{\"internalType\":\"int264\",\"name\":\"signed264\",\"type\":\"int264\"},{\"internalType\":\"uint504\",\"name\":\"unsigned504\",\"type\":\"uint504\"},{\"internalType\":\"int504\",\"name\":\"signed504\",\"type\":\"int504\"},{\"internalType\":\"uint512\",\"name\":\"unsigned512\",\"type\":\"uint512\"},{\"internalType\":\"int512\",\"name\":\"signed512\",\"type\":\"int512\"},{\"internalType\":\"bytes31\",\"name\":\"bytes31Value\",\"type\":\"bytes31\"},{\"internalType\":\"bytes32\",\"name\":\"bytes32Value\",\"type\":\"bytes32\"},{\"internalType\":\"bytes33\",\"name\":\"bytes33Value\",\"type\":\"bytes33\"},{\"internalType\":\"bytes63\",\"name\":\"bytes63Value\",\"type\":\"bytes63\"},{\"internalType\":\"bytes64\",\"name\":\"bytes64Value\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.BoundaryEdges\",\"name\":\"edges\",\"type\":\"tuple\"}],\"name\":\"echoBoundaryEdges\",\"outputs\":[{\"components\":[{\"internalType\":\"uint248\",\"name\":\"unsigned248\",\"type\":\"uint248\"},{\"internalType\":\"int248\",\"name\":\"signed248\",\"type\":\"int248\"},{\"internalType\":\"uint256\",\"name\":\"unsigned256\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"signed256\",\"type\":\"int256\"},{\"internalType\":\"uint264\",\"name\":\"unsigned264\",\"type\":\"uint264\"},{\"internalType\":\"int264\",\"name\":\"signed264\",\"type\":\"int264\"},{\"internalType\":\"uint504\",\"name\":\"unsigned504\",\"type\":\"uint504\"},{\"internalType\":\"int504\",\"name\":\"signed504\",\"type\":\"int504\"},{\"internalType\":\"uint512\",\"name\":\"unsigned512\",\"type\":\"uint512\"},{\"internalType\":\"int512\",\"name\":\"signed512\",\"type\":\"int512\"},{\"internalType\":\"bytes31\",\"name\":\"bytes31Value\",\"type\":\"bytes31\"},{\"internalType\":\"bytes32\",\"name\":\"bytes32Value\",\"type\":\"bytes32\"},{\"internalType\":\"bytes33\",\"name\":\"bytes33Value\",\"type\":\"bytes33\"},{\"internalType\":\"bytes63\",\"name\":\"bytes63Value\",\"type\":\"bytes63\"},{\"internalType\":\"bytes64\",\"name\":\"bytes64Value\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.BoundaryEdges\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16[2][2]\",\"name\":\"fixedMatrix\",\"type\":\"uint16[2][2]\"},{\"internalType\":\"uint16[2][]\",\"name\":\"rows\",\"type\":\"uint16[2][]\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord[2]\",\"name\":\"records\",\"type\":\"tuple[2]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.Record\",\"name\":\"fixedRecord\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord\",\"name\":\"dynamicRecord\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"extra\",\"type\":\"bytes\"}],\"internalType\":\"structEventEmitter.NestedRecord\",\"name\":\"nested\",\"type\":\"tuple\"}],\"name\":\"echoCompositeContainers\",\"outputs\":[{\"internalType\":\"uint16[2][2]\",\"name\":\"\",\"type\":\"uint16[2][2]\"},{\"internalType\":\"uint16[2][]\",\"name\":\"\",\"type\":\"uint16[2][]\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord[2]\",\"name\":\"\",\"type\":\"tuple[2]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.Record\",\"name\":\"fixedRecord\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord\",\"name\":\"dynamicRecord\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"extra\",\"type\":\"bytes\"}],\"internalType\":\"structEventEmitter.NestedRecord\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[2]\",\"name\":\"fixedBytes\",\"type\":\"bytes[2]\"},{\"internalType\":\"bytes[]\",\"name\":\"byteSlices\",\"type\":\"bytes[]\"},{\"internalType\":\"string[]\",\"name\":\"strings\",\"type\":\"string[]\"}],\"name\":\"echoDynamicContainers\",\"outputs\":[{\"internalType\":\"bytes[2]\",\"name\":\"\",\"type\":\"bytes[2]\"},{\"internalType\":\"bytes[]\",\"name\":\"\",\"type\":\"bytes[]\"},{\"internalType\":\"string[]\",\"name\":\"\",\"type\":\"string[]\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"callback\",\"type\":\"function\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"function(uint512)pureexternalreturns(uint512)[2]\",\"name\":\"fixedCallbacks\",\"type\":\"function[2]\"},{\"internalType\":\"function(uint512)pureexternalreturns(uint512)[]\",\"name\":\"callbacks\",\"type\":\"function[]\"},{\"components\":[{\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"callback\",\"type\":\"function\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"}],\"internalType\":\"structEventEmitter.FunctionRecord\",\"name\":\"record\",\"type\":\"tuple\"}],\"name\":\"echoFunctions\",\"outputs\":[{\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"\",\"type\":\"function\"},{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"},{\"internalType\":\"function(uint512)pureexternalreturns(uint512)[2]\",\"name\":\"\",\"type\":\"function[2]\"},{\"internalType\":\"function(uint512)pureexternalreturns(uint512)[]\",\"name\":\"\",\"type\":\"function[]\"},{\"components\":[{\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"callback\",\"type\":\"function\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"}],\"internalType\":\"structEventEmitter.FunctionRecord\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[2]\",\"name\":\"fixedAddresses\",\"type\":\"address[2]\"},{\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"},{\"internalType\":\"bytes64[2]\",\"name\":\"fixedTags\",\"type\":\"bytes64[2]\"},{\"internalType\":\"bytes64[]\",\"name\":\"tags\",\"type\":\"bytes64[]\"}],\"name\":\"echoLeafContainers\",\"outputs\":[{\"internalType\":\"address[2]\",\"name\":\"\",\"type\":\"address[2]\"},{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"},{\"internalType\":\"bytes64[2]\",\"name\":\"\",\"type\":\"bytes64[2]\"},{\"internalType\":\"bytes64[]\",\"name\":\"\",\"type\":\"bytes64[]\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord\",\"name\":\"record\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord[]\",\"name\":\"records\",\"type\":\"tuple[]\"},{\"internalType\":\"uint16[][][]\",\"name\":\"cube\",\"type\":\"uint16[][][]\"}],\"name\":\"echoNested\",\"outputs\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord\",\"name\":\"\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord[]\",\"name\":\"\",\"type\":\"tuple[]\"},{\"internalType\":\"uint16[][][]\",\"name\":\"\",\"type\":\"uint16[][][]\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"uint16[][]\",\"name\":\"values\",\"type\":\"uint16[][]\"}],\"internalType\":\"structEventEmitter.DynamicRecord\",\"name\":\"record\",\"type\":\"tuple\"},{\"internalType\":\"uint16[3]\",\"name\":\"fixedNumbers\",\"type\":\"uint16[3]\"},{\"internalType\":\"string[2]\",\"name\":\"fixedStrings\",\"type\":\"string[2]\"},{\"internalType\":\"uint16[][2]\",\"name\":\"mixed\",\"type\":\"uint16[][2]\"}],\"name\":\"emitComposite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"flag\",\"type\":\"bool\"},{\"internalType\":\"bytes5\",\"name\":\"code\",\"type\":\"bytes5\"},{\"internalType\":\"int16\",\"name\":\"delta\",\"type\":\"int16\"}],\"name\":\"emitIndexedScalars\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"marker\",\"type\":\"uint16\"},{\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"}],\"name\":\"emitPinged\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.Record\",\"name\":\"record\",\"type\":\"tuple\"}],\"name\":\"emitRecordSeen\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"value\",\"type\":\"uint16\"}],\"name\":\"emitTransformed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"name\":\"emitTransformed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"callback\",\"type\":\"function\"},{\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"}],\"name\":\"exerciseFunction\",\"outputs\":[{\"internalType\":\"function(uint512)pureexternalreturns(uint512)\",\"name\":\"\",\"type\":\"function\"},{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"code\",\"type\":\"uint512\"},{\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"}],\"internalType\":\"structEventEmitter.Record\",\"name\":\"record\",\"type\":\"tuple\"},{\"internalType\":\"uint16[][]\",\"name\":\"nested\",\"type\":\"uint16[][]\"}],\"name\":\"failComplex\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"failHalted\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"failPanic\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"failReason\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"observe\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"marker\",\"type\":\"uint16\"}],\"name\":\"pay\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"}],\"name\":\"plusOne\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"amount\",\"type\":\"uint512\"},{\"internalType\":\"int512\",\"name\":\"delta\",\"type\":\"int512\"},{\"internalType\":\"bytes64\",\"name\":\"tag\",\"type\":\"bytes64\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"note\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"store\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"name\":\"transform\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"value\",\"type\":\"uint16\"}],\"name\":\"transform\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	Bin: "0x6101006080526080516136ab3803a06136aba339a1016080a1b052610023b1610259565b5fa5b0556080519f92ee5481de7422388e95486678aefb01f1bf3880c60603dc20e4ed54c38e010516ddcc8969ed18e7498eaa002b6c490bb4bc7ab262ff92121cf7877dec523daab061007fb0a7b0a7b0a7b0a7b0a7b0610339565b608051a0b103b0c150505050506103cc565b63137f82bd6101e01b5f52604160045260445ffd5b608051603fa201603f1916a1016001600160401b03a111a2a21017156100ce576100ce610091565b608052b1b050565ba2a1a35e50603fa216a0156100fd57a0a303a201a0515f196003a6b01b6101f8161c1916b0525b505050565b5f6001600160401b03a3111561011a5761011a610091565b61012d603fa401603f19166040016100a6565bb050a2a152a3a3a3011115610140575fa0fd5b61014ea36040a301a46100d6565bb3b2505050565b5fa2603fa30112610164575fa0fd5b61014ea3a3516040a501610102565b5f60c0a2a4031215610183575fa0fd5b60805160c0a1016001600160401b03a111a2a21017156101a5576101a5610091565ba060805250a0b150a251a1526040a301516040a201526080a301516080a2015250b2b15050565b5fa2603fa301126101db575fa0fd5ba15160406001600160401b03a211156101f6576101f6610091565ba160061b610205a2a2016100a6565bb2a352a4a101a201b2a2a101b0a7a5111561021e575fa0fd5ba3a701b2505ba4a3101561024e57a25161ffffa116a0a21461023e575fa0fd5ba35250b1a301b1b0a301b0610224565bb7b650505050505050565b5fa05fa05f6101c0a6a803121561026e575fa0fd5ba5516040a70151b0b5506001600160401b03a0a2111561028c575fa0fd5ba1a801b150a8603fa3011261029f575fa0fd5b6102aea9a3516040a501610102565bb5506080a80151b150a0a211156102c3575fa0fd5b6102cfa9a3aa01610155565bb4506102dea960c0aa01610173565bb350610180a80151b150a0a211156102f4575fa0fd5b50610301a8a2a9016101cc565bb15050b2b550b2b5b0b350565b5fa151a0a452610325a16040a6016040a6016100d6565b603f01603f1916b2b0b201604001b2b15050565b5f6101c0a7a3526040a1a1a50152610353a2a501a961030e565bb150a3a2036080a50152610367a2a861030e565ba65160c0a60152a1a70151610100a601526080a70151610140a60152a4a103610180a60152a551a0a252a6a301b350b0a201b05f5ba1a110156103bc57a45161ffff16a352b3a301b3b1a301b160010161039c565b50b0bab950505050505050505050565b6132d2a06103d95f395ff3fe61010060805260043610610136575f356101e01ca0630220aca6146101e457a06304a21b1f146101fa57a0630a4635521461023657a063104821021461026857a06312f10a3f1461029557a0631697fdd4146102c357a0631d958857146102ef57a0634acb23b61461032057a0635e6d430a1461034e57a06367f630c81461037c57a0637262f1ed1461039b57a063754ea5f8146103ba57a06379fc3fe9146103e657a0639f6bff001461040557a063a30c0a8a1461042457a063a41887c71461043757a063a5aa01961461046957a063aa519c581461048857a063aff4beda146104a957a063c00cf29b146104bd57a063d19d5177146104d157a063d49f35021461050057a063d81124a31461051f57a063e0a934161461053e57a063ef28f5681461055d57a063fd3d6ef91461058c57610191565b366101915760805134a1529f107620523a781f3f64cf9f37b3ce79710303df5c374d99ebd20f91e794d27c85ed651213b1c70629c31016557dd6d2aea90c0edf51688ee6625280f1ae478b63b06040015b608051a0b103b0c1005b9faa9f3d92dd9b848c83161b2a30ac69955c3179a8cb951bac02ef95f1c6eab2627ef0b0bad7416015517f89355bb6acac34f1efbcb9683ad086675c42ad742ee45f3634608051610187b3b2b1b06113e8565b34a0156101ef575fa0fd5b506101f86105ab565b005b34a015610205575fa0fd5b50610219610214366004611480565b6105c5565b60805161022db8b7b6b5b4b3b2b1b061163b565b608051a0b103b0f35b34a015610241575fa0fd5b50610255610250366004611735565b610669565b60805161022db7b6b5b4b3b2b1b06117d6565b34a015610273575fa0fd5b5061028761028236600461182f565b610736565b608051b0a15260400161022d565b34a0156102a0575fa0fd5b506102b46102af366004611886565b610748565b60805161022db3b2b1b061196b565b34a0156102ce575fa0fd5b506102e26102dd366004611a23565b610790565b60805161022db1b0611a3a565b34a0156102fa575fa0fd5b5061030e610309366004611bb1565b61081b565b60805161022db6b5b4b3b2b1b0611cb9565b34a01561032b575fa0fd5b5061033f61033a366004611d72565b610975565b60805161022db3b2b1b0611da1565b34a015610359575fa0fd5b5061036d610368366004611dcf565b610a79565b60805161022db3b2b1b0611ed3565b34a015610387575fa0fd5b506101f8610396366004611f98565b610aad565b34a0156103a6575fa0fd5b506101f86103b5366004611ff2565b610b11565b34a0156103c5575fa0fd5b506103d96103d4366004612012565b610b6b565b60805161022db1b0612050565b34a0156103f1575fa0fd5b506101f8610400366004612012565b610bb4565b34a015610410575fa0fd5b506101f861041f366004612062565b610c11565b6101f8610432366004611ff2565b610c7f565b34a015610442575fa0fd5b50610456610451366004611ff2565b610ce1565b60805161ffffb0b116a15260400161022d565b34a015610474575fa0fd5b506101f861048336600461207c565b610ced565b34a015610493575fa0fd5b505f546080a051b1a252336040a301520161022d565b34a0156104b4575fa0fd5b506101f8610d50565b34a0156104c8575fa0fd5b506101f8610d9c565b34a0156104dc575fa0fd5b506104f06104eb366004612112565b610da6565b60805161022db4b3b2b1b0612275565b34a01561050b575fa0fd5b506101f861051a36600461231d565b610f00565b34a01561052a575fa0fd5b5061028761053936600461182f565b610f2a565b34a015610549575fa0fd5b506101f8610558366004611735565b610fd9565b34a015610568575fa0fd5b5061057c6105773660046123ce565b6110d0565b60805161022db4b3b2b1b06124c1565b34a015610597575fa0fd5b506101f86105a636600461254a565b611232565b608051632d4f04f96101e21ba152600401608051a0b103b0fd5b5fa05fa05f6105d2611246565b6105da611264565b6105e2611264565bafafafafafafafafa26003a0604002608051b0a101608052a0b2b1b0a260035fb25ba1a4101561062657a23561ffff16a152604001b1604001b1b2600101b2610604565bb2505050505050b250a1610639b061268f565bb150610644a1612786565bb050b750b750b750b750b750b750b750b750b850b850b850b850b850b850b850b8b050565b5fa05fa060c0a05fafafafafafafafafafa4a4a0a0603f016040a0b10402604001608051b0a101608052a0b3b2b1b0a1600160016101001b0316a152604001a3a3a0a2a4375fb201b1b0b15250506080a0516040603fa801a1b004a102a201a101b0b252600160016101001b03a716a152b3b850b5b650b3b4b2b350b0b1a5b150a4b0a1b0a401a3a2a0a2a4375fa1a40152603f19603fa20116b050a0a301b250505050505050b150b0b150b650b650b650b650b650b650b650b950b950b950b950b950b950b9b2505050565b5f610742a260016127ef565bb2b15050565b610750611264565b60c0a0a7a7a7a7a7610761a5612802565bb45061076da3a5612856565bb350b0b15061077ca1a36128c5565bb3bcb2bb50b2b950b0b75050505050505050565b6080a0516103c0a101a2525fa0a2526040a201a1b052b1a101a2b05260c0a101a2b052610100a101a2b052610140a101a2b052610180a101a2b0526101c0a101a2b052610200a101a2b052610240a101a2b052610280a101a2b0526102c0a101a2b052610300a101a2b052610340a101a2b052610380a101b1b0b15261074236a3b003a301a36129f7565b5fa060c061082761128b565b6080a05160c0a1a101a3525f6040a301a1b052a252b1a101a2b052adadadadadadadada5a5a0a0603f016040a0b10402604001608051b0a101608052a0b3b2b1b0a1600160016101001b0316a152604001a3a3a0a2a4375fb201a2b052506080a051610100a101b0b152b4ba50b7b850b5b6b4b550b2b3b1b250a6b16002b150a2a2a55ba1a410156108da576040a3a1013563ffffffff16b0a20152a235a1526001b3b0b301b26080b2a301b2016108ab565bb2505050505050b350a2a2a0a0608002604001608051b0a101608052a0b3b2b1b0a1600160016101001b0316a152604001a3a35fb25ba1a4101561093f576040a3a1013563ffffffff16b0a20152a235a1526001b3b0b301b26080b2a301b201610910565bb250505050505050b150b0b150a0610956b0612ba3565bb050b550b550b550b550b550b550b850b850b850b850b850b8b2505050565b5fa05fa0a6a6a6608051a263ffffffff166101e01ba15260040161099bb1a152604001b0565b6040608051a0a303a1a65afa15a0156109b6573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a110156109d757a0a20336a2a501375b50a1016080a1b0526109e8b1612bff565b608051a8a152600160016101e01b03196101e0a9b01b166040a20152b0b150604401608051a0b103b0219f2800065b3a683a11db516d737eebdbfde31143a1215db8309ed99d618397eea79367015fb8f7be42ee21cbec962a31ea7c66a4e6634e1ec07b1732cea9f20176a8a8a4608051610a65b3b2b1b0611da1565b608051a0b103b0c2b5b6b4b5b4b350505050565b610a816112b9565b60c0a0a7a7a7a7a7610a92a5612d45565bb450610a9ea3a5612d50565bb350b0b15061077ca1a3612db3565ba060010ba2600160016101d81b031916a415159f1a6d860874d13334ec39e0da5d02b556c9bc6c55e9f307d5f1256a8bac80ef452104ea5cca7fcdc787b886855cac50c1e6159cd175b295e7979bcacc535e10d2608051608051a0b103b0c4505050565b60805161ffffa216a1529f82eb6e6140210274157ff39a445a5d71ca3d56bea4d1df5bcec436712ed2b6270e6fbdff690558fa83061faafc40f08a9551f1d3d2f6bad0c140a973949029e4b0604001608051a0b103b0c150565b60c0a2a2a0a0603f016040a0b10402604001608051b0a101608052a0b3b2b1b0a1600160016101001b0316a152604001a3a3a0a2a4375fb201b1b0b15250b2b6b5505050505050565b9fb9547694bf04aeaf154c8f6ce80d7262d0a7db66a6270eee53e51ed897498a267acf6a0c2ffcc70471502f3b19a133a7ac83f6d1e86cd863c89455824cec9ad2a2a2608051610c05b2b1b0612e16565b608051a0b103b0c15050565b6080a051a235a1526040a0a40135b0a20152a2a20135a1a30152b051b0a1b00360c001a121b09f75eb1e32dfca0234457c4fdddfaa27bf2e5147d8344e2426189a01c99d011031536e3e6aa6b787bce1cefee3fb901c8f2be4c12542234b2d8e508fc96ca24848b05fb0c250565ba061ffff16339fa61e48a339d5a47fa52f0ae5ceb8d90a2dba80cfd26d610379f40047ade460af345b5190e57337c405a39169d633dc112e82875c6a66845c0c0944357d76931d34608051610cd6b1a152604001b0565b608051a0b103b0c350565b5f610742a26001612e29565b9f9427eef8c3e11954877c8f135ec4574bc9ea1e0f9006c09228f261ffec35730c754e169bf90596f5efc646e31fa627d97db407296ed31b1d68c5772ccecd88b2a4a4a4a4608051610d42b4b3b2b1b061302a565b608051a0b103b0c150505050565b6080516315925ea16101e11ba15260406004a2015260196044a20152782b269039ba30b73230b932103932bb32b93a103932b0b9b7b76101391b6084a2015260c4015b608051a0b103b0fd5b610da4613111565b565b610dae6112e0565b60c0610db8611317565b610dc061134e565ba8a8a8a8a8a46002a0604002608051b0a101608052a0b2b1b05fb05ba2a21015610e3b576080a051a0a201a252b0a302a50160025fa2a2a55ba1a41015610e1b57a23561ffff16a152604001b1604001b1b2600101b2610df9565bb2505050505050600160016101001b0316a152604001b0600101b0610ddc565b50505050b450a3a3a0a0604002604001608051b0a101608052a0b3b2b1b0a1600160016101001b0316a1526040015fb05ba2a21015610ecb576080a051a0a201a252b0a302a60160025fa2a2a55ba1a41015610eab57a23561ffff16a152604001b1604001b1b2600101b2610e89565bb2505050505050600160016101001b0316a152604001b0600101b0610e6c565b5050505050b250b0b1b250a1610ee0b0613126565bb150610eeba161317a565bb3bdb2bc50b0ba50b1b850b650505050505050565ba7a7a7a7a7a7a7a7608051632d9b57116101e11ba152600401610d93b8b7b6b5b4b3b2b1b061321c565b60805163082410816101e11ba1526004a101a2b0525fb09f__$38df29050b5681620ee2903b1353b058a5815cbfd1988bf0a0887c26d49304e21e207428a86d0c4ef12fec533515330e0e3f8bfed1cafda5df99079abf$__b06310482102b06044016040608051a0a303a1a65af415a015610fa7573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a11015610fc857a0a20336a2a501375b50a1016080a1b052610742b1612bff565ba85fa1b05550a7a9a79fc026b5100c0294ba838e25491f6c1d5cb7c0e16dc46ae5010fc1e57c054466abeb26711af204ee796cf1eba4294b66eeb40dd344a8242e981918e588e34ebd0aaaa9a9a9a9a960805161103bb6b5b4b3b2b1b061327e565b608051a0b103b0c4a2a2608051611053b2b1b06132c3565b608051a0b103b021a5a560805161106bb2b1b06132c3565b608051b0a1b003a121aba252b09f82c25909bdecbdd3ba8517cb2a592510ef2cf651e3599dafe4192e30d55e23de4e06b9b4698da2880cfdbce24bc456f847f58bf48686eb37c2737c1930f962d3b0604001608051a0b103b0c3505050505050505050565b6110d86113a2565b60c06110e26113a2565b60c0a9a9a9a9a9a9a56002a0604002608051b0a101608052a0b2b1b0a260025fb25ba1a4101561112257a235a152604001b1604001b1b2600101b2611104565bb2505050505050b550a4a4a0a0604002604001608051b0a101608052a0b3b2b1b0a1600160016101001b0316a152604001a3a35fb25ba1a4101561117657a235a152604001b1604001b1b2600101b2611158565bb250505050505050b350b0b1b2b350a26002a0604002608051b0a101608052a0b2b1b0a260025fb25ba1a410156111bd57a235a152604001b1604001b1b2600101b261119f565bb2505050505050b250a1a1a0a0604002604001608051b0a101608052a0b3b2b1b0a1600160016101001b0316a152604001a3a35fb25ba1a4101561121157a235a152604001b1604001b1b2600101b26111f3565bb250505050505050b050b050b350b350b350b350b650b650b650b6b2505050565b608051a1a15261ffffa316b0604001610c05565b608051a060c001608052a06003b06040a202a036a33750b1b2b15050565b608051a0608001608052a06002b05b60c0a1525f19b0b101b0604001a161127357b05050b0565b608051a061010001608052a06002b05b5f6040a201a1b052a1525f19b0b101b0608001a161129b57b05050b0565b6080a051610100a101a2525fa15260c06040a201a1b052b1a101a2b052a1a101b1b0b152b0565b608051a0608001608052a06002b05b6112f76113a2565b600160016101001b0316a152604001b06001b003b0a16112ef57b05050b0565b608051a0608001608052a06002b05b61132e6112b9565b600160016101001b0316a152604001b06001b003b0a161132657b05050b0565b6080a051610180a101b0b1525f60c0a201a1a152610100a301a2b052610140a301b1b0b152600160016101001b0316a1526040a10161138b6112b9565b600160016101001b0316a15260c06040b0b10152b0565b608051a0608001608052a06002b06040a202a036a33750b1b2b15050565ba1a352a1a16040a50137505fa2a2016040b0a101b1b0b152603fb0b101603f1916b0b10101b0565b6080a1525f6113fb6080a301a5a76113c0565bb050a26040a30152b4b350505050565ba0355fa1b00ba11461141b575fa0fd5bb1b050565ba035600160016101001b03a116a11461141b575fa0fd5ba035601fa1b00ba11461141b575fa0fd5ba035600160016101d81b0319a116a11461141b575fa0fd5ba060c0a101a31015610742575fa0fd5ba06080a101a31015610742575fa0fd5b5fa05fa05fa05fa0610280a9ab031215611498575fa0fd5ba83560ffa116a1146114a8575fa0fd5bb7506114b66040aa0161140b565bb6506114c46080aa01611420565bb5506114d260c0aa01611437565bb4506114e1610100aa01611448565bb3506114f1aa610140ab01611460565bb250610200a901356001600160401b03a0a2111561150d575fa0fd5b611519aca3ad01611470565bb350610240ab0135b150a0a2111561152f575fa0fd5b5061153caba2ac01611470565bb15050b2b5b850b2b5b8b0b3b650565b5fa151a0a452a06040a4016040a6015e603fa116a01561158157a0a203a501604001a0515f196003a5b01b6101f8161c1916b0525b50603f01603f1916b2b0b201604001b2b15050565b5fa26080a101a35f5b6002a110156115ce57a3a303a7526115b8a3a35161154c565b6040b7a801b7b0b350b1b0b101b060010161159f565b50b0b5b45050505050565b5fa26080a101a35f5b6002a110156115ce57a3a303a752a151a051a0a5526040b1a201b1a0a601b1b05f5ba2a1101561162457a45161ffff16a452b3a101b3b2a101b2600101611604565b50b9aa01b9b1b55050b2b0b201b1506001016115e2565b60ffa916a1525fa8a10b6040a0a401b1b0b152600160016101001b03a9166080a40152601fa8b00b60c0a40152600160016101d81b0319a716610100a40152610280b0610140a401a7a45b6003a110156116a757a15161ffff16a352b1a301b1b0a301b0600101611686565b50505050a0610200a401526116bea1a401a6611596565bb050a2a103610240a401526116d3a1a56115d9565bbbba5050505050505050505050565b5fa0a3603fa401126116f2575fa0fd5b50a1356001600160401b03a11115611708575fa0fd5b6040a301b150a36040a2a50101111561171f575fa0fd5bb250b2b050565ba035a01515a11461141b575fa0fd5b5fa05fa05fa05fa05f6101c0aaac03121561174e575fa0fd5ba935b8506040aa0135b7506080aa0135b65060c0aa0135b550610100aa01356001600160401b03a0a21115611781575fa0fd5b61178dada3ae016116e2565bb0b750b550610140ac0135b150a0a211156117a6575fa0fd5b506117b3aca2ad016116e2565bb0b450b2506117c7b050610180ab01611726565bb050b2b5b850b2b5b850b2b5b8565b5f6101c0a9a352a86040a40152a76080a40152a660c0a40152a0610100a40152611802a1a401a761154c565bb050a2a103610140a40152611817a1a661154c565bb15050a21515610180a30152b8b75050505050505050565b5f6040a2a403121561183f575fa0fd5b5035b1b050565b5fa0a3603fa40112611856575fa0fd5b50a1356001600160401b03a1111561186c575fa0fd5b6040a301b150a36040a260061ba50101111561171f575fa0fd5b5fa05fa05f60c0a6a803121561189a575fa0fd5ba5356001600160401b03a0a211156118b0575fa0fd5b6118bca9a3aa01611470565bb6506040a80135b150a0a211156118d1575fa0fd5b6118dda9a3aa01611846565bb0b650b4506080a80135b150a0a211156118f5575fa0fd5b50611902a8a2a901611846565bb6b9b5b850b3b650b2b4b3b2505050565b5fa2a251a0a5526040a0a601b5506040a260061ba401016040a6015f5ba4a1101561195e57603f19a6a40301a95261194ca3a35161154c565bb8a401b8b250b0a301b0600101611930565b50b0b7b650505050505050565b60c0a0a2525fb0610140a301b0a301a6a35b6002a110156119af5760bf19a6a50301a35261199aa4a35161154c565bb3506040b2a301b2b1b0b101b060010161197d565b5050506040a3a203a1a50152a1a651a0a452a2a401b150a2a160061ba50101a3a9015f5ba3a11015611a0157603f19a7a40301a5526119efa3a35161154c565bb4a601b4b250b0a501b06001016119d3565b5050a6a1036080a80152611a15a1a9611913565bbab950505050505050505050565b5f6103c0a2a4031215611a34575fa0fd5b50b1b050565ba1516001600160f81b0316a1526103c0a1016040a30151611a606040a401a2601e0bb052565b506080a30151611a7c6080a401a2600160016101001b0316b052565b5060c0a30151611a9160c0a401a2601f0bb052565b50610100a3a10151600160016101081b0316b0a30152610140a0a4015160200bb0a30152610180a0a40151600160016101f81b0316b0a301526101c0a0a40151603e0bb0a30152610200a0a40151b0a30152610240a0a40151b0a30152610280a0a40151600160016101081b031916b0a301526102c0a0a40151600160016101001b031916b0a30152610300a0a401516001600160f81b031916b0a30152610340a0a4015160ff1916b0a30152610380b2a30151b2b0b101b1b0b152b0565ba0610100a101a31015610742575fa0fd5b5fa0a3603fa40112611b71575fa0fd5b50a1356001600160401b03a11115611b87575fa0fd5b6040a301b150a36040a260071ba50101111561171f575fa0fd5b5f60c0a2a4031215611a34575fa0fd5b5fa05fa05fa05fa0610240a9ab031215611bc9575fa0fd5ba835b7506040a9013563ffffffff16b6506080a901356001600160401b03a0a21115611bf3575fa0fd5b611bffaca3ad016116e2565bb0b850b650a6b150611c14ac60c0ad01611b50565bb5506101c0ab0135b150a0a21115611c2a575fa0fd5b611c36aca3ad01611b61565bb0b550b350610200ab0135b150a0a21115611c4f575fa0fd5b5061153caba2ac01611ba1565ba25263ffffffff166040b0b10152565ba0516040b0b10151b0b163ffffffffb0b116b0565b5f611c8ba2611c6c565b611c96a5a2a4611c5c565b50506080a2015160c06080a50152611cb160c0a501a261154c565bb4b350505050565b5f610240611cc8a3a9ab611c5c565b6080a16080a50152611cdca2a501a961154c565bb15060c0a401a75f5b6002a11015611d1457611cf7a2611c6c565b611d02a5a2a4611c5c565b5050b1a301b1b0a301b0600101611ce5565b505050a3a2036101c0a50152a551a0a3526040a0a801b301b05f5ba1a11015611d5d57611d40a5611c6c565b611d4ba5a2a4611c5c565b5050b3a301b3b1a301b1600101611d2f565b5050a4a103610200a601526116d3a1a7611c81565b5fa05f60c0a4a6031215611d84575fa0fd5b5050a135b36040a3013563ffffffff16b3506080b0b20135b1b050565b60c0a101611db0a2a5a7611c5c565ba26080a30152b4b350505050565b5f610100a2a4031215611a34575fa0fd5b5fa05fa05f60c0a6a8031215611de3575fa0fd5ba5356001600160401b03a0a21115611df9575fa0fd5b6118bca9a3aa01611dbe565b5fa2a251a0a5526040a0a601b550a0a260061ba40101a1a6015f5ba4a1101561195e57a5a303603f1901a952a151a051a0a552b0a501b0a5a501b05f5ba1a11015611e6257a35161ffff16a352b2a701b2b1a701b1600101611e42565b5050b9a501b9b35050b0a301b0600101611e20565b5f610100a251a4526040a30151a16040a60152611e96a2a601a261154c565bb150506080a30151a4a2036080a60152611eb0a2a261154c565bb1505060c0a30151a4a20360c0a60152611ecaa2a2611e05565bb5b45050505050565b60c0a1525f611ee560c0a301a6611e77565b6040a3a203a1a50152a1a651a0a452a2a401b150a2a160061ba50101a3a9015f5ba3a11015611f3457603f19a7a40301a552611f22a3a351611e77565bb4a601b4b250b0a501b0600101611f06565b5050a6a1036080a80152a751a0a252a4a201b550b2506006a3b01ba101a401b150a3a8015f5ba4a11015611f8857603f19a3a50301a752611f76a4a351611e05565bb6a601b6b350b0a501b0600101611f5a565b50b1bab950505050505050505050565b5fa05f60c0a4a6031215611faa575fa0fd5b611fb3a4611726565bb250611fc16040a501611448565bb1506080a40135a060010ba114611fd6575fa0fd5ba0b15050b250b250b2565ba03561ffffa116a11461141b575fa0fd5b5f6040a2a4031215612002575fa0fd5b61200ba2611fe1565bb3b2505050565b5fa06040a3a5031215612023575fa0fd5ba2356001600160401b03a11115612038575fa0fd5b612044a5a2a6016116e2565bb0b6b0b550b350505050565b6040a1525f61200b6040a301a461154c565b5f60c0a2a4031215612072575fa0fd5b61200ba3a3611ba1565b5fa05fa0610180a5a7031215612090575fa0fd5ba4356001600160401b03a0a211156120a6575fa0fd5b6120b2a8a3a901611dbe565bb5506120c1a86040a901611460565bb450610100a70135b150a0a211156120d7575fa0fd5b6120e3a8a3a901611470565bb350610140a70135b150a0a211156120f9575fa0fd5b50612106a7a2a801611470565bb15050b2b5b1b450b250565b5fa05fa05f6101c0a6a8031215612127575fa0fd5b612131a7a7611b50565bb450610100a601356001600160401b03a0a2111561214d575fa0fd5b612159a9a3aa01611b61565bb0b650b450610140b150a7a20135a1a11115612173575fa0fd5b61217faaa2ab01611470565bb45050610180a80135a1a11115612194575fa0fd5ba801b050a0a903a213156121a6575fa0fd5ba0b2505050b2b550b2b5b0b350565b5fa2a2a25b6002a110156121dd57a15161ffff16a3526040b2a301b2b0b101b06001016121ba565b5050506080a301b050b2b15050565b5fa26080a101a35f5b6002a110156115ce57a3a303a75261220ea3a351611e77565b6040b7a801b7b0b350b1b0b101b06001016121f5565b5f610140a251a051a5526040a101516040a601526080a101516080a60152506040a30151a160c0a6015261225aa2a601a2611e77565bb150506080a30151a4a203610100a60152611ecaa2a261154c565b5f6101c0a2a101a3a8a45b6002a110156122a557612294a3a3516121b5565bb2506040b1b0b101b0600101612280565b505050610100a401b1b0b152a551b0a1b052610200a301b06040b0a1a8015f5ba2a110156122e6576122d8a5a3516121b5565bb450b0a301b06001016122c5565b50505050a2a103610140a401526122fda1a66121ec565bb050a2a103610180a40152612312a1a5612224565bb7b650505050505050565b5fa05fa05fa05fa06101c0a9ab031215612335575fa0fd5ba835b7506040a901356001600160401b03a0a21115612352575fa0fd5b61235eaca3ad016116e2565bb0b950b7506080ab0135b150a0a21115612376575fa0fd5b612382aca3ad016116e2565bb0b750b550a5b150612397ac60c0ad01611ba1565bb450610180ab0135b150a0a211156123ad575fa0fd5b506123baaba2ac01611846565bb9bcb8bb50b6b950b4b7b3b6b2b5b4505050565b5fa05fa05fa0610180a7a90312156123e4575fa0fd5b6123eea8a8611470565bb5506080a701356001600160401b03a0a21115612409575fa0fd5b612415aaa3ab01611846565bb0b750b550a5b15061242aaa60c0ab01611470565bb450610140a90135b150a0a21115612440575fa0fd5b5061244da9a2aa01611846565bb7bab6b950b4b750b2b5b3b4b2505050565ba05f5b6002a1101561248157a151a4526040b3a401b3b0b101b0600101612462565b50505050565b5fa151a0a4526040a0a501b4506040a4015f5ba3a110156124b657a151a752b5a201b5b0a201b060010161249a565b50b4b5b45050505050565b5f610180a2a101a3a8a45b6002a110156124eb57a151a3526040b2a301b2b0b101b06001016124cc565b5050506080a401b1b0b152a551b0a1b0526101c0a301b06040b0a1a8015f5ba2a1101561252657a151a552b3a301b3b0a301b060010161250a565b5050505061253760c0a401a661245f565ba2a103610140a40152612312a1a5612487565b5fa06080a3a503121561255b575fa0fd5b612564a3611fe1565bb46040b3b0b30135b3505050565b63137f82bd6101e01b5f52604160045260445ffd5b6080516103c0a1016001600160401b03a111a2a21017156125aa576125aa612572565b608052b0565b60805160c0a1016001600160401b03a111a2a21017156125aa576125aa612572565b6080a051b0a1016001600160401b03a111a2a21017156125aa576125aa612572565b608051603fa201603f1916a1016001600160401b03a111a2a210171561261c5761261c612572565b608052b1b050565b5fa2603fa30112612633575fa0fd5ba1356001600160401b03a1111561264c5761264c612572565b61265f603fa201603f19166040016125f4565ba1a152a46040a3a601011115612673575fa0fd5ba16040a5016040a301375fb1a101604001b1b0b152b3b2505050565b5f6126986125d2565ba06080a40136a111156126a9575fa0fd5ba45ba1a110156126e357a0356001600160401b03a111156126c8575fa0fd5b6126d436a2a901612624565ba552506040b3a401b3016126ab565b50b0b4b350505050565b5f6001600160401b03a2111561270557612705612572565b5060061b604001b0565b5fa2603fa3011261271e575fa0fd5ba135604061273361272ea36126ed565b6125f4565ba0a3a2526040a201b1506040a460061ba70101b350a6a41115612754575fa0fd5b6040a6015ba4a1101561277b5761ffff61276da2611fe1565b16a352b1a301b1a301612759565b50b6b5505050505050565b5f61278f6125d2565ba06080a40136a111156127a0575fa0fd5ba45ba1a110156126e357a0356001600160401b03a111156127bf575fa0fd5b6127cb36a2a90161270f565ba552506040b3a401b3016127a2565b63137f82bd6101e01b5f52601160045260445ffd5ba0a201a0a21115610742576107426127da565b5f61280b6125d2565ba06080a40136a1111561281c575fa0fd5ba45ba1a110156126e357a0356001600160401b03a1111561283b575fa0fd5b61284736a2a901612624565ba552506040b3a401b30161281e565b5f61286361272ea46126ed565ba0a4a2526040a0a301b250a560061ba50136a11115612880575fa0fd5ba55ba1a110156128b957a0356001600160401b03a1111561289f575fa0fd5b6128ab36a2aa01612624565ba65250b3a201b3a201612882565b50b1b6b5505050505050565b5f6128d261272ea46126ed565ba0a4a2526040a0a301b250a560061ba50136a111156128ef575fa0fd5ba55ba1a110156128b957a0356001600160401b03a1111561290e575fa0fd5b61291a36a2aa01612624565ba65250b3a201b3a2016128f1565ba0356001600160f81b03a116a11461141b575fa0fd5ba035601ea1b00ba11461141b575fa0fd5ba035600160016101081b03a116a11461141b575fa0fd5ba0356020a1b00ba11461141b575fa0fd5ba035600160016101f81b03a116a11461141b575fa0fd5ba035603ea1b00ba11461141b575fa0fd5ba035600160016101081b0319a116a11461141b575fa0fd5ba035600160016101001b0319a116a11461141b575fa0fd5ba0356001600160f81b0319a116a11461141b575fa0fd5ba03560ff19a116a11461141b575fa0fd5b5f6103c0a2a4031215612a08575fa0fd5b612a10612587565b612a29612a1ca4612928565b6001600160f81b0316a252565b612a42612a386040a50161293e565b601e0b6040a30152565b612a62612a516080a501611420565b600160016101001b03166080a30152565b612a7b612a7160c0a501611437565b601f0b60c0a30152565b610100612a9c612a8ca2a60161294f565b600160016101081b0316a3a30152565b50610140612ab7612aaea2a601612966565b60200ba3a30152565b50610180612ad9612ac9a2a601612977565b600160016101f81b0316a3a30152565b506101c0612af4612aeba2a60161298e565b603e0ba3a30152565b50610200a3a10135b0a20152610240a0a40135b0a20152610280612b2d612b1ca2a60161299f565b600160016101081b031916a3a30152565b506102c0612b50612b3fa2a6016129b7565b600160016101001b031916a3a30152565b50610300612b72612b62a2a6016129cf565b6001600160f81b031916a3a30152565b50610340612b8e612b84a2a6016129e6565b60ff1916a3a30152565b50610380b2a30135b2a101b2b0b25250b1b050565b5f60c0a236031215612bb3575fa0fd5b612bbb6125b0565ba235a1526040a0a4013563ffffffff16b0a201526080a301356001600160401b03a11115612be7575fa0fd5b612bf336a2a601612624565b6080a3015250b2b15050565b5f6040a2a4031215612c0f575fa0fd5b5051b1b050565b5fa2603fa30112612c25575fa0fd5ba1356040612c3561272ea36126ed565ba2a1526006b2b0b21ba401a101b1a1a101b0a6a41115612c53575fa0fd5ba2a6015ba4a1101561277b57a0356001600160401b03a11115612c74575fa0fd5b612c82a9a6a3ab010161270f565ba45250b1a301b1a301612c57565b5f610100a0a3a5031215612ca2575fa0fd5b608051b0a101b06001600160401b03a0a311a2a4101715612cc557612cc5612572565ba2608052a1b350a435a2526040a50135b250a0a31115612ce3575fa0fd5b612cefa6a4a701612624565b6040a301526080a50135b250a0a31115612d07575fa0fd5b612d13a6a4a701612624565b6080a3015260c0a50135b250a0a31115612d2b575fa0fd5b50612d38a5a3a601612c16565b60c0a201525050b2b15050565b5f61074236a3612c90565b5f612d5d61272ea46126ed565ba0a4a2526040a0a301b250a560061ba50136a11115612d7a575fa0fd5ba55ba1a110156128b957a0356001600160401b03a11115612d99575fa0fd5b612da536a2aa01612c90565ba65250b3a201b3a201612d7c565b5f612dc061272ea46126ed565ba0a4a2526040a0a301b250a560061ba50136a11115612ddd575fa0fd5ba55ba1a110156128b957a0356001600160401b03a11115612dfc575fa0fd5b612e0836a2aa01612c16565ba65250b3a201b3a201612ddf565b6040a1525f611cb16040a301a4a66113c0565b61ffffa1a116a3a21601b0a0a21115612e4457612e446127da565b50b2b15050565b5fa0a3356001600160401b03a0a21115612e63575fa0fd5ba4a201b150603f193601a2113660401117a5a3101715612e81575fa0fd5ba135b2506040a201b350a0a31115612e97575fa0fd5b50a101604001a2a11036a2111715612ead575fa0fd5b50b250b2b050565b5fa0a3356001600160401b03a0a21115612ecd575fa0fd5ba4a201b150603f193601a2113660401117a5a3101715612eeb575fa0fd5ba135b2506040a201b350a0a31115612f01575fa0fd5b506006a2b01b01604001a2a11036a2111715612ead575fa0fd5ba1a3525f6040a0a501b450a25f5ba5a110156124b65761ffff612f3da3611fe1565b16a752b5a201b5b0a201b0600101612f29565b5fa3a3a5526040a0a601b5506040a560061ba30101a45f5ba7a1101561195e57a4a303603f1901a952612f83a2a8612eb5565b612f8ea5a2a4612f1b565bbaa601bab4505050b0a301b0600101612f68565b5fa26080a101a35f5b6002a110156115ce57a3a303a752612fc3a2a7612e4b565b612fcea5a2a46113c0565b6040b9aa01b9b0b550b3b0b301b25050600101612fab565b5fa26080a101a35f5b6002a110156115ce57a3a303a752613007a2a7612eb5565b613012a5a2a4612f1b565b6040b9aa01b9b0b550b3b0b301b25050600101612fef565b610180a0a252a535b0a201525f6040613045a1a801a8612e4b565b610100a06101c0a7015261305e610280a701a3a56113c0565bb25061306d6080ab01ab612e4b565bb25061017f19a0a8a60301610200a90152613089a5a5a46113c0565bb45061309860c0ad01ad612eb5565bb450b150a0a8a60301610240a90152506130b3a4a4a3612f50565bb350506040a601b150a85f5b6003a110156130e75761ffff6130d4a3611fe1565b16a452b2a501b2b0a501b06001016130bf565b5050a5a303b0a60152506130fba1a7612fa2565bb15050a2a103610140a40152612312a1a5612fe6565b63137f82bd6101e01b5f52600160045260445ffd5b5f61312f6125d2565ba06080a40136a11115613140575fa0fd5ba45ba1a110156126e357a0356001600160401b03a1111561315f575fa0fd5b61316b36a2a901612c90565ba552506040b3a401b301613142565b5fa13603610140a1121561318c575fa0fd5b6131946125b0565b60c0a212156131a1575fa0fd5b6131a96125b0565ba435a1526040a0a60135b0a201526080a0a60135b0a20152a15260c0a40135b1506001600160401b03a0a311156131de575fa0fd5b6131ea36a4a701612c90565b6040a30152610100a50135b250a0a31115613203575fa0fd5b5061321036a3a601612624565b6080a20152b3b2505050565b5f6101c0aaa352a06040a40152613236a1a401aaac6113c0565bb050a2a1036080a4015261324ba1a8aa6113c0565bb050a53560c0a401526040a60135610100a401526080a60135610140a40152a2a103610180a401526116d3a1a5a7612f50565b5f610100a8a352a06040a40152613298a1a401a8aa6113c0565bb050a2a1036080a401526132ada1a6a86113c0565bb15050a2151560c0a30152b7b650505050505050565ba1a3a2375fb101b0a152b1b05056",
}

// EventEmitterABI is the input ABI used to generate the binding from.
// Deprecated: Use EventEmitterMetaData.ABI instead.
var EventEmitterABI = EventEmitterMetaData.ABI

// EventEmitterBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use EventEmitterMetaData.Bin instead.
var EventEmitterBin = EventEmitterMetaData.Bin

// DeployEventEmitter deploys a new QRL contract, binding an instance of EventEmitter to it.
func DeployEventEmitter(auth *bind.TransactOpts, backend bind.ContractBackend, initial *big.Int, note string, payload []byte, record EventEmitterRecord, numbers []uint16) (common.Address, *types.Transaction, *EventEmitter, error) {
	parsed, err := EventEmitterMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	math512Addr, _, _, _ := DeployMath512(auth, backend)
	EventEmitterBin = strings.ReplaceAll(EventEmitterBin, "__$38df29050b5681620ee2903b1353b058a5815cbfd1988bf0a0887c26d49304e21e207428a86d0c4ef12fec533515330e0e3f8bfed1cafda5df99079abf$__", math512Addr.String()[1:])

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(EventEmitterBin), backend, initial, note, payload, record, numbers)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &EventEmitter{EventEmitterCaller: EventEmitterCaller{contract: contract}, EventEmitterTransactor: EventEmitterTransactor{contract: contract}, EventEmitterFilterer: EventEmitterFilterer{contract: contract}}, nil
}

// EventEmitter is an auto generated Go binding around a QRL contract.
type EventEmitter struct {
	EventEmitterCaller     // Read-only binding to the contract
	EventEmitterTransactor // Write-only binding to the contract
	EventEmitterFilterer   // Log filterer for contract events
}

// EventEmitterCaller is an auto generated read-only Go binding around a QRL contract.
type EventEmitterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventEmitterTransactor is an auto generated write-only Go binding around a QRL contract.
type EventEmitterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventEmitterFilterer is an auto generated log filtering Go binding around a QRL contract events.
type EventEmitterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventEmitterSession is an auto generated Go binding around a QRL contract,
// with pre-set call and transact options.
type EventEmitterSession struct {
	Contract     *EventEmitter     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EventEmitterCallerSession is an auto generated read-only Go binding around a QRL contract,
// with pre-set call options.
type EventEmitterCallerSession struct {
	Contract *EventEmitterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// EventEmitterTransactorSession is an auto generated write-only Go binding around a QRL contract,
// with pre-set transact options.
type EventEmitterTransactorSession struct {
	Contract     *EventEmitterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// EventEmitterRaw is an auto generated low-level Go binding around a QRL contract.
type EventEmitterRaw struct {
	Contract *EventEmitter // Generic contract binding to access the raw methods on
}

// EventEmitterCallerRaw is an auto generated low-level read-only Go binding around a QRL contract.
type EventEmitterCallerRaw struct {
	Contract *EventEmitterCaller // Generic read-only contract binding to access the raw methods on
}

// EventEmitterTransactorRaw is an auto generated low-level write-only Go binding around a QRL contract.
type EventEmitterTransactorRaw struct {
	Contract *EventEmitterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEventEmitter creates a new instance of EventEmitter, bound to a specific deployed contract.
func NewEventEmitter(address common.Address, backend bind.ContractBackend) (*EventEmitter, error) {
	contract, err := bindEventEmitter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EventEmitter{EventEmitterCaller: EventEmitterCaller{contract: contract}, EventEmitterTransactor: EventEmitterTransactor{contract: contract}, EventEmitterFilterer: EventEmitterFilterer{contract: contract}}, nil
}

// NewEventEmitterCaller creates a new read-only instance of EventEmitter, bound to a specific deployed contract.
func NewEventEmitterCaller(address common.Address, caller bind.ContractCaller) (*EventEmitterCaller, error) {
	contract, err := bindEventEmitter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EventEmitterCaller{contract: contract}, nil
}

// NewEventEmitterTransactor creates a new write-only instance of EventEmitter, bound to a specific deployed contract.
func NewEventEmitterTransactor(address common.Address, transactor bind.ContractTransactor) (*EventEmitterTransactor, error) {
	contract, err := bindEventEmitter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EventEmitterTransactor{contract: contract}, nil
}

// NewEventEmitterFilterer creates a new log filterer instance of EventEmitter, bound to a specific deployed contract.
func NewEventEmitterFilterer(address common.Address, filterer bind.ContractFilterer) (*EventEmitterFilterer, error) {
	contract, err := bindEventEmitter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EventEmitterFilterer{contract: contract}, nil
}

// bindEventEmitter binds a generic wrapper to an already deployed contract.
func bindEventEmitter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EventEmitterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EventEmitter *EventEmitterRaw) Call(opts *bind.CallOpts, result *[]any, method string, params ...any) error {
	return _EventEmitter.Contract.EventEmitterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EventEmitter *EventEmitterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventEmitter.Contract.EventEmitterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EventEmitter *EventEmitterRaw) Transact(opts *bind.TransactOpts, method string, params ...any) (*types.Transaction, error) {
	return _EventEmitter.Contract.EventEmitterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EventEmitter *EventEmitterCallerRaw) Call(opts *bind.CallOpts, result *[]any, method string, params ...any) error {
	return _EventEmitter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EventEmitter *EventEmitterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventEmitter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EventEmitter *EventEmitterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...any) (*types.Transaction, error) {
	return _EventEmitter.Contract.contract.Transact(opts, method, params...)
}

// AddViaLibrary is a free data retrieval call binding the contract method 0xd81124a3.
//
// Hyperion: function addViaLibrary(uint512 value) pure returns(uint512)
func (_EventEmitter *EventEmitterCaller) AddViaLibrary(opts *bind.CallOpts, value *big.Int) (*big.Int, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "addViaLibrary", value)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AddViaLibrary is a free data retrieval call binding the contract method 0xd81124a3.
//
// Hyperion: function addViaLibrary(uint512 value) pure returns(uint512)
func (_EventEmitter *EventEmitterSession) AddViaLibrary(value *big.Int) (*big.Int, error) {
	return _EventEmitter.Contract.AddViaLibrary(&_EventEmitter.CallOpts, value)
}

// AddViaLibrary is a free data retrieval call binding the contract method 0xd81124a3.
//
// Hyperion: function addViaLibrary(uint512 value) pure returns(uint512)
func (_EventEmitter *EventEmitterCallerSession) AddViaLibrary(value *big.Int) (*big.Int, error) {
	return _EventEmitter.Contract.AddViaLibrary(&_EventEmitter.CallOpts, value)
}

// Echo is a free data retrieval call binding the contract method 0x0a463552.
//
// Hyperion: function echo(uint512 amount, int512 delta, bytes64 tag, address recipient, bytes payload, string note, bool enabled) pure returns(uint512, int512, bytes64, address, bytes, string, bool)
func (_EventEmitter *EventEmitterCaller) Echo(opts *bind.CallOpts, amount *big.Int, delta *big.Int, tag [64]byte, recipient common.Address, payload []byte, note string, enabled bool) (*big.Int, *big.Int, [64]byte, common.Address, []byte, string, bool, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echo", amount, delta, tag, recipient, payload, note, enabled)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new([64]byte), *new(common.Address), *new([]byte), *new(string), *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new([64]byte)).(*[64]byte)
	out3 := *abi.ConvertType(out[3], new(common.Address)).(*common.Address)
	out4 := *abi.ConvertType(out[4], new([]byte)).(*[]byte)
	out5 := *abi.ConvertType(out[5], new(string)).(*string)
	out6 := *abi.ConvertType(out[6], new(bool)).(*bool)

	return out0, out1, out2, out3, out4, out5, out6, err

}

// Echo is a free data retrieval call binding the contract method 0x0a463552.
//
// Hyperion: function echo(uint512 amount, int512 delta, bytes64 tag, address recipient, bytes payload, string note, bool enabled) pure returns(uint512, int512, bytes64, address, bytes, string, bool)
func (_EventEmitter *EventEmitterSession) Echo(amount *big.Int, delta *big.Int, tag [64]byte, recipient common.Address, payload []byte, note string, enabled bool) (*big.Int, *big.Int, [64]byte, common.Address, []byte, string, bool, error) {
	return _EventEmitter.Contract.Echo(&_EventEmitter.CallOpts, amount, delta, tag, recipient, payload, note, enabled)
}

// Echo is a free data retrieval call binding the contract method 0x0a463552.
//
// Hyperion: function echo(uint512 amount, int512 delta, bytes64 tag, address recipient, bytes payload, string note, bool enabled) pure returns(uint512, int512, bytes64, address, bytes, string, bool)
func (_EventEmitter *EventEmitterCallerSession) Echo(amount *big.Int, delta *big.Int, tag [64]byte, recipient common.Address, payload []byte, note string, enabled bool) (*big.Int, *big.Int, [64]byte, common.Address, []byte, string, bool, error) {
	return _EventEmitter.Contract.Echo(&_EventEmitter.CallOpts, amount, delta, tag, recipient, payload, note, enabled)
}

// EchoBoundaries is a free data retrieval call binding the contract method 0x04a21b1f.
//
// Hyperion: function echoBoundaries(uint8 smallUnsigned, int8 smallSigned, uint256 wideUnsigned, int256 wideSigned, bytes5 shortBytes, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed) pure returns(uint8, int8, uint256, int256, bytes5, uint16[3], string[2], uint16[][2])
func (_EventEmitter *EventEmitterCaller) EchoBoundaries(opts *bind.CallOpts, smallUnsigned uint8, smallSigned int8, wideUnsigned *big.Int, wideSigned *big.Int, shortBytes [5]byte, fixedNumbers [3]uint16, fixedStrings [2]string, mixed [2][]uint16) (uint8, int8, *big.Int, *big.Int, [5]byte, [3]uint16, [2]string, [2][]uint16, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echoBoundaries", smallUnsigned, smallSigned, wideUnsigned, wideSigned, shortBytes, fixedNumbers, fixedStrings, mixed)

	if err != nil {
		return *new(uint8), *new(int8), *new(*big.Int), *new(*big.Int), *new([5]byte), *new([3]uint16), *new([2]string), *new([2][]uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	out1 := *abi.ConvertType(out[1], new(int8)).(*int8)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	out4 := *abi.ConvertType(out[4], new([5]byte)).(*[5]byte)
	out5 := *abi.ConvertType(out[5], new([3]uint16)).(*[3]uint16)
	out6 := *abi.ConvertType(out[6], new([2]string)).(*[2]string)
	out7 := *abi.ConvertType(out[7], new([2][]uint16)).(*[2][]uint16)

	return out0, out1, out2, out3, out4, out5, out6, out7, err

}

// EchoBoundaries is a free data retrieval call binding the contract method 0x04a21b1f.
//
// Hyperion: function echoBoundaries(uint8 smallUnsigned, int8 smallSigned, uint256 wideUnsigned, int256 wideSigned, bytes5 shortBytes, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed) pure returns(uint8, int8, uint256, int256, bytes5, uint16[3], string[2], uint16[][2])
func (_EventEmitter *EventEmitterSession) EchoBoundaries(smallUnsigned uint8, smallSigned int8, wideUnsigned *big.Int, wideSigned *big.Int, shortBytes [5]byte, fixedNumbers [3]uint16, fixedStrings [2]string, mixed [2][]uint16) (uint8, int8, *big.Int, *big.Int, [5]byte, [3]uint16, [2]string, [2][]uint16, error) {
	return _EventEmitter.Contract.EchoBoundaries(&_EventEmitter.CallOpts, smallUnsigned, smallSigned, wideUnsigned, wideSigned, shortBytes, fixedNumbers, fixedStrings, mixed)
}

// EchoBoundaries is a free data retrieval call binding the contract method 0x04a21b1f.
//
// Hyperion: function echoBoundaries(uint8 smallUnsigned, int8 smallSigned, uint256 wideUnsigned, int256 wideSigned, bytes5 shortBytes, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed) pure returns(uint8, int8, uint256, int256, bytes5, uint16[3], string[2], uint16[][2])
func (_EventEmitter *EventEmitterCallerSession) EchoBoundaries(smallUnsigned uint8, smallSigned int8, wideUnsigned *big.Int, wideSigned *big.Int, shortBytes [5]byte, fixedNumbers [3]uint16, fixedStrings [2]string, mixed [2][]uint16) (uint8, int8, *big.Int, *big.Int, [5]byte, [3]uint16, [2]string, [2][]uint16, error) {
	return _EventEmitter.Contract.EchoBoundaries(&_EventEmitter.CallOpts, smallUnsigned, smallSigned, wideUnsigned, wideSigned, shortBytes, fixedNumbers, fixedStrings, mixed)
}

// EchoBoundaryEdges is a free data retrieval call binding the contract method 0x1697fdd4.
//
// Hyperion: function echoBoundaryEdges((uint248,int248,uint256,int256,uint264,int264,uint504,int504,uint512,int512,bytes31,bytes32,bytes33,bytes63,bytes64) edges) pure returns((uint248,int248,uint256,int256,uint264,int264,uint504,int504,uint512,int512,bytes31,bytes32,bytes33,bytes63,bytes64))
func (_EventEmitter *EventEmitterCaller) EchoBoundaryEdges(opts *bind.CallOpts, edges EventEmitterBoundaryEdges) (EventEmitterBoundaryEdges, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echoBoundaryEdges", edges)

	if err != nil {
		return *new(EventEmitterBoundaryEdges), err
	}

	out0 := *abi.ConvertType(out[0], new(EventEmitterBoundaryEdges)).(*EventEmitterBoundaryEdges)

	return out0, err

}

// EchoBoundaryEdges is a free data retrieval call binding the contract method 0x1697fdd4.
//
// Hyperion: function echoBoundaryEdges((uint248,int248,uint256,int256,uint264,int264,uint504,int504,uint512,int512,bytes31,bytes32,bytes33,bytes63,bytes64) edges) pure returns((uint248,int248,uint256,int256,uint264,int264,uint504,int504,uint512,int512,bytes31,bytes32,bytes33,bytes63,bytes64))
func (_EventEmitter *EventEmitterSession) EchoBoundaryEdges(edges EventEmitterBoundaryEdges) (EventEmitterBoundaryEdges, error) {
	return _EventEmitter.Contract.EchoBoundaryEdges(&_EventEmitter.CallOpts, edges)
}

// EchoBoundaryEdges is a free data retrieval call binding the contract method 0x1697fdd4.
//
// Hyperion: function echoBoundaryEdges((uint248,int248,uint256,int256,uint264,int264,uint504,int504,uint512,int512,bytes31,bytes32,bytes33,bytes63,bytes64) edges) pure returns((uint248,int248,uint256,int256,uint264,int264,uint504,int504,uint512,int512,bytes31,bytes32,bytes33,bytes63,bytes64))
func (_EventEmitter *EventEmitterCallerSession) EchoBoundaryEdges(edges EventEmitterBoundaryEdges) (EventEmitterBoundaryEdges, error) {
	return _EventEmitter.Contract.EchoBoundaryEdges(&_EventEmitter.CallOpts, edges)
}

// EchoCompositeContainers is a free data retrieval call binding the contract method 0xd19d5177.
//
// Hyperion: function echoCompositeContainers(uint16[2][2] fixedMatrix, uint16[2][] rows, (uint512,string,bytes,uint16[][])[2] records, ((uint512,address,bytes64),(uint512,string,bytes,uint16[][]),bytes) nested) pure returns(uint16[2][2], uint16[2][], (uint512,string,bytes,uint16[][])[2], ((uint512,address,bytes64),(uint512,string,bytes,uint16[][]),bytes))
func (_EventEmitter *EventEmitterCaller) EchoCompositeContainers(opts *bind.CallOpts, fixedMatrix [2][2]uint16, rows [][2]uint16, records [2]EventEmitterDynamicRecord, nested EventEmitterNestedRecord) ([2][2]uint16, [][2]uint16, [2]EventEmitterDynamicRecord, EventEmitterNestedRecord, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echoCompositeContainers", fixedMatrix, rows, records, nested)

	if err != nil {
		return *new([2][2]uint16), *new([][2]uint16), *new([2]EventEmitterDynamicRecord), *new(EventEmitterNestedRecord), err
	}

	out0 := *abi.ConvertType(out[0], new([2][2]uint16)).(*[2][2]uint16)
	out1 := *abi.ConvertType(out[1], new([][2]uint16)).(*[][2]uint16)
	out2 := *abi.ConvertType(out[2], new([2]EventEmitterDynamicRecord)).(*[2]EventEmitterDynamicRecord)
	out3 := *abi.ConvertType(out[3], new(EventEmitterNestedRecord)).(*EventEmitterNestedRecord)

	return out0, out1, out2, out3, err

}

// EchoCompositeContainers is a free data retrieval call binding the contract method 0xd19d5177.
//
// Hyperion: function echoCompositeContainers(uint16[2][2] fixedMatrix, uint16[2][] rows, (uint512,string,bytes,uint16[][])[2] records, ((uint512,address,bytes64),(uint512,string,bytes,uint16[][]),bytes) nested) pure returns(uint16[2][2], uint16[2][], (uint512,string,bytes,uint16[][])[2], ((uint512,address,bytes64),(uint512,string,bytes,uint16[][]),bytes))
func (_EventEmitter *EventEmitterSession) EchoCompositeContainers(fixedMatrix [2][2]uint16, rows [][2]uint16, records [2]EventEmitterDynamicRecord, nested EventEmitterNestedRecord) ([2][2]uint16, [][2]uint16, [2]EventEmitterDynamicRecord, EventEmitterNestedRecord, error) {
	return _EventEmitter.Contract.EchoCompositeContainers(&_EventEmitter.CallOpts, fixedMatrix, rows, records, nested)
}

// EchoCompositeContainers is a free data retrieval call binding the contract method 0xd19d5177.
//
// Hyperion: function echoCompositeContainers(uint16[2][2] fixedMatrix, uint16[2][] rows, (uint512,string,bytes,uint16[][])[2] records, ((uint512,address,bytes64),(uint512,string,bytes,uint16[][]),bytes) nested) pure returns(uint16[2][2], uint16[2][], (uint512,string,bytes,uint16[][])[2], ((uint512,address,bytes64),(uint512,string,bytes,uint16[][]),bytes))
func (_EventEmitter *EventEmitterCallerSession) EchoCompositeContainers(fixedMatrix [2][2]uint16, rows [][2]uint16, records [2]EventEmitterDynamicRecord, nested EventEmitterNestedRecord) ([2][2]uint16, [][2]uint16, [2]EventEmitterDynamicRecord, EventEmitterNestedRecord, error) {
	return _EventEmitter.Contract.EchoCompositeContainers(&_EventEmitter.CallOpts, fixedMatrix, rows, records, nested)
}

// EchoDynamicContainers is a free data retrieval call binding the contract method 0x12f10a3f.
//
// Hyperion: function echoDynamicContainers(bytes[2] fixedBytes, bytes[] byteSlices, string[] strings) pure returns(bytes[2], bytes[], string[])
func (_EventEmitter *EventEmitterCaller) EchoDynamicContainers(opts *bind.CallOpts, fixedBytes [2][]byte, byteSlices [][]byte, strings []string) ([2][]byte, [][]byte, []string, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echoDynamicContainers", fixedBytes, byteSlices, strings)

	if err != nil {
		return *new([2][]byte), *new([][]byte), *new([]string), err
	}

	out0 := *abi.ConvertType(out[0], new([2][]byte)).(*[2][]byte)
	out1 := *abi.ConvertType(out[1], new([][]byte)).(*[][]byte)
	out2 := *abi.ConvertType(out[2], new([]string)).(*[]string)

	return out0, out1, out2, err

}

// EchoDynamicContainers is a free data retrieval call binding the contract method 0x12f10a3f.
//
// Hyperion: function echoDynamicContainers(bytes[2] fixedBytes, bytes[] byteSlices, string[] strings) pure returns(bytes[2], bytes[], string[])
func (_EventEmitter *EventEmitterSession) EchoDynamicContainers(fixedBytes [2][]byte, byteSlices [][]byte, strings []string) ([2][]byte, [][]byte, []string, error) {
	return _EventEmitter.Contract.EchoDynamicContainers(&_EventEmitter.CallOpts, fixedBytes, byteSlices, strings)
}

// EchoDynamicContainers is a free data retrieval call binding the contract method 0x12f10a3f.
//
// Hyperion: function echoDynamicContainers(bytes[2] fixedBytes, bytes[] byteSlices, string[] strings) pure returns(bytes[2], bytes[], string[])
func (_EventEmitter *EventEmitterCallerSession) EchoDynamicContainers(fixedBytes [2][]byte, byteSlices [][]byte, strings []string) ([2][]byte, [][]byte, []string, error) {
	return _EventEmitter.Contract.EchoDynamicContainers(&_EventEmitter.CallOpts, fixedBytes, byteSlices, strings)
}

// EchoFunctions is a free data retrieval call binding the contract method 0x1d958857.
//
// Hyperion: function echoFunctions(function callback, string note, function[2] fixedCallbacks, function[] callbacks, (function,string) record) pure returns(function, string, function[2], function[], (function,string))
func (_EventEmitter *EventEmitterCaller) EchoFunctions(opts *bind.CallOpts, callback [68]byte, note string, fixedCallbacks [2][68]byte, callbacks [][68]byte, record EventEmitterFunctionRecord) ([68]byte, string, [2][68]byte, [][68]byte, EventEmitterFunctionRecord, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echoFunctions", callback, note, fixedCallbacks, callbacks, record)

	if err != nil {
		return *new([68]byte), *new(string), *new([2][68]byte), *new([][68]byte), *new(EventEmitterFunctionRecord), err
	}

	out0 := *abi.ConvertType(out[0], new([68]byte)).(*[68]byte)
	out1 := *abi.ConvertType(out[1], new(string)).(*string)
	out2 := *abi.ConvertType(out[2], new([2][68]byte)).(*[2][68]byte)
	out3 := *abi.ConvertType(out[3], new([][68]byte)).(*[][68]byte)
	out4 := *abi.ConvertType(out[4], new(EventEmitterFunctionRecord)).(*EventEmitterFunctionRecord)

	return out0, out1, out2, out3, out4, err

}

// EchoFunctions is a free data retrieval call binding the contract method 0x1d958857.
//
// Hyperion: function echoFunctions(function callback, string note, function[2] fixedCallbacks, function[] callbacks, (function,string) record) pure returns(function, string, function[2], function[], (function,string))
func (_EventEmitter *EventEmitterSession) EchoFunctions(callback [68]byte, note string, fixedCallbacks [2][68]byte, callbacks [][68]byte, record EventEmitterFunctionRecord) ([68]byte, string, [2][68]byte, [][68]byte, EventEmitterFunctionRecord, error) {
	return _EventEmitter.Contract.EchoFunctions(&_EventEmitter.CallOpts, callback, note, fixedCallbacks, callbacks, record)
}

// EchoFunctions is a free data retrieval call binding the contract method 0x1d958857.
//
// Hyperion: function echoFunctions(function callback, string note, function[2] fixedCallbacks, function[] callbacks, (function,string) record) pure returns(function, string, function[2], function[], (function,string))
func (_EventEmitter *EventEmitterCallerSession) EchoFunctions(callback [68]byte, note string, fixedCallbacks [2][68]byte, callbacks [][68]byte, record EventEmitterFunctionRecord) ([68]byte, string, [2][68]byte, [][68]byte, EventEmitterFunctionRecord, error) {
	return _EventEmitter.Contract.EchoFunctions(&_EventEmitter.CallOpts, callback, note, fixedCallbacks, callbacks, record)
}

// EchoLeafContainers is a free data retrieval call binding the contract method 0xef28f568.
//
// Hyperion: function echoLeafContainers(address[2] fixedAddresses, address[] addresses, bytes64[2] fixedTags, bytes64[] tags) pure returns(address[2], address[], bytes64[2], bytes64[])
func (_EventEmitter *EventEmitterCaller) EchoLeafContainers(opts *bind.CallOpts, fixedAddresses [2]common.Address, addresses []common.Address, fixedTags [2][64]byte, tags [][64]byte) ([2]common.Address, []common.Address, [2][64]byte, [][64]byte, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echoLeafContainers", fixedAddresses, addresses, fixedTags, tags)

	if err != nil {
		return *new([2]common.Address), *new([]common.Address), *new([2][64]byte), *new([][64]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([2]common.Address)).(*[2]common.Address)
	out1 := *abi.ConvertType(out[1], new([]common.Address)).(*[]common.Address)
	out2 := *abi.ConvertType(out[2], new([2][64]byte)).(*[2][64]byte)
	out3 := *abi.ConvertType(out[3], new([][64]byte)).(*[][64]byte)

	return out0, out1, out2, out3, err

}

// EchoLeafContainers is a free data retrieval call binding the contract method 0xef28f568.
//
// Hyperion: function echoLeafContainers(address[2] fixedAddresses, address[] addresses, bytes64[2] fixedTags, bytes64[] tags) pure returns(address[2], address[], bytes64[2], bytes64[])
func (_EventEmitter *EventEmitterSession) EchoLeafContainers(fixedAddresses [2]common.Address, addresses []common.Address, fixedTags [2][64]byte, tags [][64]byte) ([2]common.Address, []common.Address, [2][64]byte, [][64]byte, error) {
	return _EventEmitter.Contract.EchoLeafContainers(&_EventEmitter.CallOpts, fixedAddresses, addresses, fixedTags, tags)
}

// EchoLeafContainers is a free data retrieval call binding the contract method 0xef28f568.
//
// Hyperion: function echoLeafContainers(address[2] fixedAddresses, address[] addresses, bytes64[2] fixedTags, bytes64[] tags) pure returns(address[2], address[], bytes64[2], bytes64[])
func (_EventEmitter *EventEmitterCallerSession) EchoLeafContainers(fixedAddresses [2]common.Address, addresses []common.Address, fixedTags [2][64]byte, tags [][64]byte) ([2]common.Address, []common.Address, [2][64]byte, [][64]byte, error) {
	return _EventEmitter.Contract.EchoLeafContainers(&_EventEmitter.CallOpts, fixedAddresses, addresses, fixedTags, tags)
}

// EchoNested is a free data retrieval call binding the contract method 0x5e6d430a.
//
// Hyperion: function echoNested((uint512,string,bytes,uint16[][]) record, (uint512,string,bytes,uint16[][])[] records, uint16[][][] cube) pure returns((uint512,string,bytes,uint16[][]), (uint512,string,bytes,uint16[][])[], uint16[][][])
func (_EventEmitter *EventEmitterCaller) EchoNested(opts *bind.CallOpts, record EventEmitterDynamicRecord, records []EventEmitterDynamicRecord, cube [][][]uint16) (EventEmitterDynamicRecord, []EventEmitterDynamicRecord, [][][]uint16, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "echoNested", record, records, cube)

	if err != nil {
		return *new(EventEmitterDynamicRecord), *new([]EventEmitterDynamicRecord), *new([][][]uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(EventEmitterDynamicRecord)).(*EventEmitterDynamicRecord)
	out1 := *abi.ConvertType(out[1], new([]EventEmitterDynamicRecord)).(*[]EventEmitterDynamicRecord)
	out2 := *abi.ConvertType(out[2], new([][][]uint16)).(*[][][]uint16)

	return out0, out1, out2, err

}

// EchoNested is a free data retrieval call binding the contract method 0x5e6d430a.
//
// Hyperion: function echoNested((uint512,string,bytes,uint16[][]) record, (uint512,string,bytes,uint16[][])[] records, uint16[][][] cube) pure returns((uint512,string,bytes,uint16[][]), (uint512,string,bytes,uint16[][])[], uint16[][][])
func (_EventEmitter *EventEmitterSession) EchoNested(record EventEmitterDynamicRecord, records []EventEmitterDynamicRecord, cube [][][]uint16) (EventEmitterDynamicRecord, []EventEmitterDynamicRecord, [][][]uint16, error) {
	return _EventEmitter.Contract.EchoNested(&_EventEmitter.CallOpts, record, records, cube)
}

// EchoNested is a free data retrieval call binding the contract method 0x5e6d430a.
//
// Hyperion: function echoNested((uint512,string,bytes,uint16[][]) record, (uint512,string,bytes,uint16[][])[] records, uint16[][][] cube) pure returns((uint512,string,bytes,uint16[][]), (uint512,string,bytes,uint16[][])[], uint16[][][])
func (_EventEmitter *EventEmitterCallerSession) EchoNested(record EventEmitterDynamicRecord, records []EventEmitterDynamicRecord, cube [][][]uint16) (EventEmitterDynamicRecord, []EventEmitterDynamicRecord, [][][]uint16, error) {
	return _EventEmitter.Contract.EchoNested(&_EventEmitter.CallOpts, record, records, cube)
}

// FailComplex is a free data retrieval call binding the contract method 0xd49f3502.
//
// Hyperion: function failComplex(uint512 code, string reason, bytes payload, (uint512,address,bytes64) record, uint16[][] nested) pure returns()
func (_EventEmitter *EventEmitterCaller) FailComplex(opts *bind.CallOpts, code *big.Int, reason string, payload []byte, record EventEmitterRecord, nested [][]uint16) error {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "failComplex", code, reason, payload, record, nested)

	if err != nil {
		return err
	}

	return err

}

// FailComplex is a free data retrieval call binding the contract method 0xd49f3502.
//
// Hyperion: function failComplex(uint512 code, string reason, bytes payload, (uint512,address,bytes64) record, uint16[][] nested) pure returns()
func (_EventEmitter *EventEmitterSession) FailComplex(code *big.Int, reason string, payload []byte, record EventEmitterRecord, nested [][]uint16) error {
	return _EventEmitter.Contract.FailComplex(&_EventEmitter.CallOpts, code, reason, payload, record, nested)
}

// FailComplex is a free data retrieval call binding the contract method 0xd49f3502.
//
// Hyperion: function failComplex(uint512 code, string reason, bytes payload, (uint512,address,bytes64) record, uint16[][] nested) pure returns()
func (_EventEmitter *EventEmitterCallerSession) FailComplex(code *big.Int, reason string, payload []byte, record EventEmitterRecord, nested [][]uint16) error {
	return _EventEmitter.Contract.FailComplex(&_EventEmitter.CallOpts, code, reason, payload, record, nested)
}

// FailHalted is a free data retrieval call binding the contract method 0x0220aca6.
//
// Hyperion: function failHalted() pure returns()
func (_EventEmitter *EventEmitterCaller) FailHalted(opts *bind.CallOpts) error {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "failHalted")

	if err != nil {
		return err
	}

	return err

}

// FailHalted is a free data retrieval call binding the contract method 0x0220aca6.
//
// Hyperion: function failHalted() pure returns()
func (_EventEmitter *EventEmitterSession) FailHalted() error {
	return _EventEmitter.Contract.FailHalted(&_EventEmitter.CallOpts)
}

// FailHalted is a free data retrieval call binding the contract method 0x0220aca6.
//
// Hyperion: function failHalted() pure returns()
func (_EventEmitter *EventEmitterCallerSession) FailHalted() error {
	return _EventEmitter.Contract.FailHalted(&_EventEmitter.CallOpts)
}

// FailPanic is a free data retrieval call binding the contract method 0xc00cf29b.
//
// Hyperion: function failPanic() pure returns()
func (_EventEmitter *EventEmitterCaller) FailPanic(opts *bind.CallOpts) error {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "failPanic")

	if err != nil {
		return err
	}

	return err

}

// FailPanic is a free data retrieval call binding the contract method 0xc00cf29b.
//
// Hyperion: function failPanic() pure returns()
func (_EventEmitter *EventEmitterSession) FailPanic() error {
	return _EventEmitter.Contract.FailPanic(&_EventEmitter.CallOpts)
}

// FailPanic is a free data retrieval call binding the contract method 0xc00cf29b.
//
// Hyperion: function failPanic() pure returns()
func (_EventEmitter *EventEmitterCallerSession) FailPanic() error {
	return _EventEmitter.Contract.FailPanic(&_EventEmitter.CallOpts)
}

// FailReason is a free data retrieval call binding the contract method 0xaff4beda.
//
// Hyperion: function failReason() pure returns()
func (_EventEmitter *EventEmitterCaller) FailReason(opts *bind.CallOpts) error {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "failReason")

	if err != nil {
		return err
	}

	return err

}

// FailReason is a free data retrieval call binding the contract method 0xaff4beda.
//
// Hyperion: function failReason() pure returns()
func (_EventEmitter *EventEmitterSession) FailReason() error {
	return _EventEmitter.Contract.FailReason(&_EventEmitter.CallOpts)
}

// FailReason is a free data retrieval call binding the contract method 0xaff4beda.
//
// Hyperion: function failReason() pure returns()
func (_EventEmitter *EventEmitterCallerSession) FailReason() error {
	return _EventEmitter.Contract.FailReason(&_EventEmitter.CallOpts)
}

// Observe is a free data retrieval call binding the contract method 0xaa519c58.
//
// Hyperion: function observe() view returns(uint512 value, address caller)
func (_EventEmitter *EventEmitterCaller) Observe(opts *bind.CallOpts) (struct {
	Value  *big.Int
	Caller common.Address
}, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "observe")

	outstruct := new(struct {
		Value  *big.Int
		Caller common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Caller = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// Observe is a free data retrieval call binding the contract method 0xaa519c58.
//
// Hyperion: function observe() view returns(uint512 value, address caller)
func (_EventEmitter *EventEmitterSession) Observe() (struct {
	Value  *big.Int
	Caller common.Address
}, error) {
	return _EventEmitter.Contract.Observe(&_EventEmitter.CallOpts)
}

// Observe is a free data retrieval call binding the contract method 0xaa519c58.
//
// Hyperion: function observe() view returns(uint512 value, address caller)
func (_EventEmitter *EventEmitterCallerSession) Observe() (struct {
	Value  *big.Int
	Caller common.Address
}, error) {
	return _EventEmitter.Contract.Observe(&_EventEmitter.CallOpts)
}

// PlusOne is a free data retrieval call binding the contract method 0x10482102.
//
// Hyperion: function plusOne(uint512 value) pure returns(uint512)
func (_EventEmitter *EventEmitterCaller) PlusOne(opts *bind.CallOpts, value *big.Int) (*big.Int, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "plusOne", value)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PlusOne is a free data retrieval call binding the contract method 0x10482102.
//
// Hyperion: function plusOne(uint512 value) pure returns(uint512)
func (_EventEmitter *EventEmitterSession) PlusOne(value *big.Int) (*big.Int, error) {
	return _EventEmitter.Contract.PlusOne(&_EventEmitter.CallOpts, value)
}

// PlusOne is a free data retrieval call binding the contract method 0x10482102.
//
// Hyperion: function plusOne(uint512 value) pure returns(uint512)
func (_EventEmitter *EventEmitterCallerSession) PlusOne(value *big.Int) (*big.Int, error) {
	return _EventEmitter.Contract.PlusOne(&_EventEmitter.CallOpts, value)
}

// Transform is a free data retrieval call binding the contract method 0x754ea5f8.
//
// Hyperion: function transform(string value) pure returns(string)
func (_EventEmitter *EventEmitterCaller) Transform(opts *bind.CallOpts, value string) (string, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "transform", value)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Transform is a free data retrieval call binding the contract method 0x754ea5f8.
//
// Hyperion: function transform(string value) pure returns(string)
func (_EventEmitter *EventEmitterSession) Transform(value string) (string, error) {
	return _EventEmitter.Contract.Transform(&_EventEmitter.CallOpts, value)
}

// Transform is a free data retrieval call binding the contract method 0x754ea5f8.
//
// Hyperion: function transform(string value) pure returns(string)
func (_EventEmitter *EventEmitterCallerSession) Transform(value string) (string, error) {
	return _EventEmitter.Contract.Transform(&_EventEmitter.CallOpts, value)
}

// Transform0 is a free data retrieval call binding the contract method 0xa41887c7.
//
// Hyperion: function transform(uint16 value) pure returns(uint16)
func (_EventEmitter *EventEmitterCaller) Transform0(opts *bind.CallOpts, value uint16) (uint16, error) {
	var out []any
	err := _EventEmitter.contract.Call(opts, &out, "transform0", value)

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// Transform0 is a free data retrieval call binding the contract method 0xa41887c7.
//
// Hyperion: function transform(uint16 value) pure returns(uint16)
func (_EventEmitter *EventEmitterSession) Transform0(value uint16) (uint16, error) {
	return _EventEmitter.Contract.Transform0(&_EventEmitter.CallOpts, value)
}

// Transform0 is a free data retrieval call binding the contract method 0xa41887c7.
//
// Hyperion: function transform(uint16 value) pure returns(uint16)
func (_EventEmitter *EventEmitterCallerSession) Transform0(value uint16) (uint16, error) {
	return _EventEmitter.Contract.Transform0(&_EventEmitter.CallOpts, value)
}

// EmitComposite is a paid mutator transaction binding the contract method 0xa5aa0196.
//
// Hyperion: function emitComposite((uint512,string,bytes,uint16[][]) record, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed) returns()
func (_EventEmitter *EventEmitterTransactor) EmitComposite(opts *bind.TransactOpts, record EventEmitterDynamicRecord, fixedNumbers [3]uint16, fixedStrings [2]string, mixed [2][]uint16) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "emitComposite", record, fixedNumbers, fixedStrings, mixed)
}

// EmitComposite is a paid mutator transaction binding the contract method 0xa5aa0196.
//
// Hyperion: function emitComposite((uint512,string,bytes,uint16[][]) record, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed) returns()
func (_EventEmitter *EventEmitterSession) EmitComposite(record EventEmitterDynamicRecord, fixedNumbers [3]uint16, fixedStrings [2]string, mixed [2][]uint16) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitComposite(&_EventEmitter.TransactOpts, record, fixedNumbers, fixedStrings, mixed)
}

// EmitComposite is a paid mutator transaction binding the contract method 0xa5aa0196.
//
// Hyperion: function emitComposite((uint512,string,bytes,uint16[][]) record, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed) returns()
func (_EventEmitter *EventEmitterTransactorSession) EmitComposite(record EventEmitterDynamicRecord, fixedNumbers [3]uint16, fixedStrings [2]string, mixed [2][]uint16) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitComposite(&_EventEmitter.TransactOpts, record, fixedNumbers, fixedStrings, mixed)
}

// EmitIndexedScalars is a paid mutator transaction binding the contract method 0x67f630c8.
//
// Hyperion: function emitIndexedScalars(bool flag, bytes5 code, int16 delta) returns()
func (_EventEmitter *EventEmitterTransactor) EmitIndexedScalars(opts *bind.TransactOpts, flag bool, code [5]byte, delta int16) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "emitIndexedScalars", flag, code, delta)
}

// EmitIndexedScalars is a paid mutator transaction binding the contract method 0x67f630c8.
//
// Hyperion: function emitIndexedScalars(bool flag, bytes5 code, int16 delta) returns()
func (_EventEmitter *EventEmitterSession) EmitIndexedScalars(flag bool, code [5]byte, delta int16) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitIndexedScalars(&_EventEmitter.TransactOpts, flag, code, delta)
}

// EmitIndexedScalars is a paid mutator transaction binding the contract method 0x67f630c8.
//
// Hyperion: function emitIndexedScalars(bool flag, bytes5 code, int16 delta) returns()
func (_EventEmitter *EventEmitterTransactorSession) EmitIndexedScalars(flag bool, code [5]byte, delta int16) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitIndexedScalars(&_EventEmitter.TransactOpts, flag, code, delta)
}

// EmitPinged is a paid mutator transaction binding the contract method 0xfd3d6ef9.
//
// Hyperion: function emitPinged(uint16 marker, uint512 value) returns()
func (_EventEmitter *EventEmitterTransactor) EmitPinged(opts *bind.TransactOpts, marker uint16, value *big.Int) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "emitPinged", marker, value)
}

// EmitPinged is a paid mutator transaction binding the contract method 0xfd3d6ef9.
//
// Hyperion: function emitPinged(uint16 marker, uint512 value) returns()
func (_EventEmitter *EventEmitterSession) EmitPinged(marker uint16, value *big.Int) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitPinged(&_EventEmitter.TransactOpts, marker, value)
}

// EmitPinged is a paid mutator transaction binding the contract method 0xfd3d6ef9.
//
// Hyperion: function emitPinged(uint16 marker, uint512 value) returns()
func (_EventEmitter *EventEmitterTransactorSession) EmitPinged(marker uint16, value *big.Int) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitPinged(&_EventEmitter.TransactOpts, marker, value)
}

// EmitRecordSeen is a paid mutator transaction binding the contract method 0x9f6bff00.
//
// Hyperion: function emitRecordSeen((uint512,address,bytes64) record) returns()
func (_EventEmitter *EventEmitterTransactor) EmitRecordSeen(opts *bind.TransactOpts, record EventEmitterRecord) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "emitRecordSeen", record)
}

// EmitRecordSeen is a paid mutator transaction binding the contract method 0x9f6bff00.
//
// Hyperion: function emitRecordSeen((uint512,address,bytes64) record) returns()
func (_EventEmitter *EventEmitterSession) EmitRecordSeen(record EventEmitterRecord) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitRecordSeen(&_EventEmitter.TransactOpts, record)
}

// EmitRecordSeen is a paid mutator transaction binding the contract method 0x9f6bff00.
//
// Hyperion: function emitRecordSeen((uint512,address,bytes64) record) returns()
func (_EventEmitter *EventEmitterTransactorSession) EmitRecordSeen(record EventEmitterRecord) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitRecordSeen(&_EventEmitter.TransactOpts, record)
}

// EmitTransformed is a paid mutator transaction binding the contract method 0x7262f1ed.
//
// Hyperion: function emitTransformed(uint16 value) returns()
func (_EventEmitter *EventEmitterTransactor) EmitTransformed(opts *bind.TransactOpts, value uint16) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "emitTransformed", value)
}

// EmitTransformed is a paid mutator transaction binding the contract method 0x7262f1ed.
//
// Hyperion: function emitTransformed(uint16 value) returns()
func (_EventEmitter *EventEmitterSession) EmitTransformed(value uint16) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitTransformed(&_EventEmitter.TransactOpts, value)
}

// EmitTransformed is a paid mutator transaction binding the contract method 0x7262f1ed.
//
// Hyperion: function emitTransformed(uint16 value) returns()
func (_EventEmitter *EventEmitterTransactorSession) EmitTransformed(value uint16) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitTransformed(&_EventEmitter.TransactOpts, value)
}

// EmitTransformed0 is a paid mutator transaction binding the contract method 0x79fc3fe9.
//
// Hyperion: function emitTransformed(string value) returns()
func (_EventEmitter *EventEmitterTransactor) EmitTransformed0(opts *bind.TransactOpts, value string) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "emitTransformed0", value)
}

// EmitTransformed0 is a paid mutator transaction binding the contract method 0x79fc3fe9.
//
// Hyperion: function emitTransformed(string value) returns()
func (_EventEmitter *EventEmitterSession) EmitTransformed0(value string) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitTransformed0(&_EventEmitter.TransactOpts, value)
}

// EmitTransformed0 is a paid mutator transaction binding the contract method 0x79fc3fe9.
//
// Hyperion: function emitTransformed(string value) returns()
func (_EventEmitter *EventEmitterTransactorSession) EmitTransformed0(value string) (*types.Transaction, error) {
	return _EventEmitter.Contract.EmitTransformed0(&_EventEmitter.TransactOpts, value)
}

// ExerciseFunction is a paid mutator transaction binding the contract method 0x4acb23b6.
//
// Hyperion: function exerciseFunction(function callback, uint512 value) returns(function, uint512)
func (_EventEmitter *EventEmitterTransactor) ExerciseFunction(opts *bind.TransactOpts, callback [68]byte, value *big.Int) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "exerciseFunction", callback, value)
}

// ExerciseFunction is a paid mutator transaction binding the contract method 0x4acb23b6.
//
// Hyperion: function exerciseFunction(function callback, uint512 value) returns(function, uint512)
func (_EventEmitter *EventEmitterSession) ExerciseFunction(callback [68]byte, value *big.Int) (*types.Transaction, error) {
	return _EventEmitter.Contract.ExerciseFunction(&_EventEmitter.TransactOpts, callback, value)
}

// ExerciseFunction is a paid mutator transaction binding the contract method 0x4acb23b6.
//
// Hyperion: function exerciseFunction(function callback, uint512 value) returns(function, uint512)
func (_EventEmitter *EventEmitterTransactorSession) ExerciseFunction(callback [68]byte, value *big.Int) (*types.Transaction, error) {
	return _EventEmitter.Contract.ExerciseFunction(&_EventEmitter.TransactOpts, callback, value)
}

// Pay is a paid mutator transaction binding the contract method 0xa30c0a8a.
//
// Hyperion: function pay(uint16 marker) payable returns()
func (_EventEmitter *EventEmitterTransactor) Pay(opts *bind.TransactOpts, marker uint16) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "pay", marker)
}

// Pay is a paid mutator transaction binding the contract method 0xa30c0a8a.
//
// Hyperion: function pay(uint16 marker) payable returns()
func (_EventEmitter *EventEmitterSession) Pay(marker uint16) (*types.Transaction, error) {
	return _EventEmitter.Contract.Pay(&_EventEmitter.TransactOpts, marker)
}

// Pay is a paid mutator transaction binding the contract method 0xa30c0a8a.
//
// Hyperion: function pay(uint16 marker) payable returns()
func (_EventEmitter *EventEmitterTransactorSession) Pay(marker uint16) (*types.Transaction, error) {
	return _EventEmitter.Contract.Pay(&_EventEmitter.TransactOpts, marker)
}

// Store is a paid mutator transaction binding the contract method 0xe0a93416.
//
// Hyperion: function store(uint512 amount, int512 delta, bytes64 tag, address recipient, bytes payload, string note, bool enabled) returns()
func (_EventEmitter *EventEmitterTransactor) Store(opts *bind.TransactOpts, amount *big.Int, delta *big.Int, tag [64]byte, recipient common.Address, payload []byte, note string, enabled bool) (*types.Transaction, error) {
	return _EventEmitter.contract.Transact(opts, "store", amount, delta, tag, recipient, payload, note, enabled)
}

// Store is a paid mutator transaction binding the contract method 0xe0a93416.
//
// Hyperion: function store(uint512 amount, int512 delta, bytes64 tag, address recipient, bytes payload, string note, bool enabled) returns()
func (_EventEmitter *EventEmitterSession) Store(amount *big.Int, delta *big.Int, tag [64]byte, recipient common.Address, payload []byte, note string, enabled bool) (*types.Transaction, error) {
	return _EventEmitter.Contract.Store(&_EventEmitter.TransactOpts, amount, delta, tag, recipient, payload, note, enabled)
}

// Store is a paid mutator transaction binding the contract method 0xe0a93416.
//
// Hyperion: function store(uint512 amount, int512 delta, bytes64 tag, address recipient, bytes payload, string note, bool enabled) returns()
func (_EventEmitter *EventEmitterTransactorSession) Store(amount *big.Int, delta *big.Int, tag [64]byte, recipient common.Address, payload []byte, note string, enabled bool) (*types.Transaction, error) {
	return _EventEmitter.Contract.Store(&_EventEmitter.TransactOpts, amount, delta, tag, recipient, payload, note, enabled)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Hyperion: fallback() payable returns()
func (_EventEmitter *EventEmitterTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _EventEmitter.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Hyperion: fallback() payable returns()
func (_EventEmitter *EventEmitterSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _EventEmitter.Contract.Fallback(&_EventEmitter.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Hyperion: fallback() payable returns()
func (_EventEmitter *EventEmitterTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _EventEmitter.Contract.Fallback(&_EventEmitter.TransactOpts, calldata)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Hyperion: receive() payable returns()
func (_EventEmitter *EventEmitterTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventEmitter.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Hyperion: receive() payable returns()
func (_EventEmitter *EventEmitterSession) Receive() (*types.Transaction, error) {
	return _EventEmitter.Contract.Receive(&_EventEmitter.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Hyperion: receive() payable returns()
func (_EventEmitter *EventEmitterTransactorSession) Receive() (*types.Transaction, error) {
	return _EventEmitter.Contract.Receive(&_EventEmitter.TransactOpts)
}

// EventEmitterCompositeIterator is returned from FilterComposite and is used to iterate over the raw logs and unpacked data for Composite events raised by the EventEmitter contract.
type EventEmitterCompositeIterator struct {
	Event *EventEmitterComposite // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterCompositeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterComposite)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterComposite)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterCompositeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterCompositeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterComposite represents a Composite event raised by the EventEmitter contract.
type EventEmitterComposite struct {
	Record       EventEmitterDynamicRecord
	FixedNumbers [3]uint16
	FixedStrings [2]string
	Mixed        [2][]uint16
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterComposite is a free log retrieval operation binding the contract event 0x9427eef8c3e11954877c8f135ec4574bc9ea1e0f9006c09228f261ffec35730c754e169bf90596f5efc646e31fa627d97db407296ed31b1d68c5772ccecd88b2.
//
// Hyperion: event Composite((uint512,string,bytes,uint16[][]) record, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed)
func (_EventEmitter *EventEmitterFilterer) FilterComposite(opts *bind.FilterOpts) (*EventEmitterCompositeIterator, error) {

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Composite")
	if err != nil {
		return nil, err
	}
	return &EventEmitterCompositeIterator{contract: _EventEmitter.contract, event: "Composite", logs: logs, sub: sub}, nil
}

// WatchComposite is a free log subscription operation binding the contract event 0x9427eef8c3e11954877c8f135ec4574bc9ea1e0f9006c09228f261ffec35730c754e169bf90596f5efc646e31fa627d97db407296ed31b1d68c5772ccecd88b2.
//
// Hyperion: event Composite((uint512,string,bytes,uint16[][]) record, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed)
func (_EventEmitter *EventEmitterFilterer) WatchComposite(opts *bind.WatchOpts, sink chan<- *EventEmitterComposite) (event.Subscription, error) {

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Composite")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterComposite)
				if err := _EventEmitter.contract.UnpackLog(event, "Composite", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseComposite is a log parse operation binding the contract event 0x9427eef8c3e11954877c8f135ec4574bc9ea1e0f9006c09228f261ffec35730c754e169bf90596f5efc646e31fa627d97db407296ed31b1d68c5772ccecd88b2.
//
// Hyperion: event Composite((uint512,string,bytes,uint16[][]) record, uint16[3] fixedNumbers, string[2] fixedStrings, uint16[][2] mixed)
func (_EventEmitter *EventEmitterFilterer) ParseComposite(log types.Log) (*EventEmitterComposite, error) {
	event := new(EventEmitterComposite)
	if err := _EventEmitter.contract.UnpackLog(event, "Composite", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterDeployedIterator is returned from FilterDeployed and is used to iterate over the raw logs and unpacked data for Deployed events raised by the EventEmitter contract.
type EventEmitterDeployedIterator struct {
	Event *EventEmitterDeployed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterDeployed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterDeployed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterDeployed represents a Deployed event raised by the EventEmitter contract.
type EventEmitterDeployed struct {
	Value   *big.Int
	Note    string
	Payload []byte
	Record  EventEmitterRecord
	Numbers []uint16
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDeployed is a free log retrieval operation binding the contract event 0x92ee5481de7422388e95486678aefb01f1bf3880c60603dc20e4ed54c38e010516ddcc8969ed18e7498eaa002b6c490bb4bc7ab262ff92121cf7877dec523daa.
//
// Hyperion: event Deployed(uint512 value, string note, bytes payload, (uint512,address,bytes64) record, uint16[] numbers)
func (_EventEmitter *EventEmitterFilterer) FilterDeployed(opts *bind.FilterOpts) (*EventEmitterDeployedIterator, error) {

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Deployed")
	if err != nil {
		return nil, err
	}
	return &EventEmitterDeployedIterator{contract: _EventEmitter.contract, event: "Deployed", logs: logs, sub: sub}, nil
}

// WatchDeployed is a free log subscription operation binding the contract event 0x92ee5481de7422388e95486678aefb01f1bf3880c60603dc20e4ed54c38e010516ddcc8969ed18e7498eaa002b6c490bb4bc7ab262ff92121cf7877dec523daa.
//
// Hyperion: event Deployed(uint512 value, string note, bytes payload, (uint512,address,bytes64) record, uint16[] numbers)
func (_EventEmitter *EventEmitterFilterer) WatchDeployed(opts *bind.WatchOpts, sink chan<- *EventEmitterDeployed) (event.Subscription, error) {

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Deployed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterDeployed)
				if err := _EventEmitter.contract.UnpackLog(event, "Deployed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDeployed is a log parse operation binding the contract event 0x92ee5481de7422388e95486678aefb01f1bf3880c60603dc20e4ed54c38e010516ddcc8969ed18e7498eaa002b6c490bb4bc7ab262ff92121cf7877dec523daa.
//
// Hyperion: event Deployed(uint512 value, string note, bytes payload, (uint512,address,bytes64) record, uint16[] numbers)
func (_EventEmitter *EventEmitterFilterer) ParseDeployed(log types.Log) (*EventEmitterDeployed, error) {
	event := new(EventEmitterDeployed)
	if err := _EventEmitter.contract.UnpackLog(event, "Deployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterDynamicIterator is returned from FilterDynamic and is used to iterate over the raw logs and unpacked data for Dynamic events raised by the EventEmitter contract.
type EventEmitterDynamicIterator struct {
	Event *EventEmitterDynamic // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterDynamicIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterDynamic)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterDynamic)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterDynamicIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterDynamicIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterDynamic represents a Dynamic event raised by the EventEmitter contract.
type EventEmitterDynamic struct {
	Payload common.Hash512
	Note    common.Hash512
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDynamic is a free log retrieval operation binding the contract event 0x82c25909bdecbdd3ba8517cb2a592510ef2cf651e3599dafe4192e30d55e23de4e06b9b4698da2880cfdbce24bc456f847f58bf48686eb37c2737c1930f962d3.
//
// Hyperion: event Dynamic(bytes indexed payload, string indexed note, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) FilterDynamic(opts *bind.FilterOpts, payload [][]byte, note []string) (*EventEmitterDynamicIterator, error) {

	var payloadRule []any
	for _, payloadItem := range payload {
		payloadRule = append(payloadRule, payloadItem)
	}
	var noteRule []any
	for _, noteItem := range note {
		noteRule = append(noteRule, noteItem)
	}

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Dynamic", payloadRule, noteRule)
	if err != nil {
		return nil, err
	}
	return &EventEmitterDynamicIterator{contract: _EventEmitter.contract, event: "Dynamic", logs: logs, sub: sub}, nil
}

// WatchDynamic is a free log subscription operation binding the contract event 0x82c25909bdecbdd3ba8517cb2a592510ef2cf651e3599dafe4192e30d55e23de4e06b9b4698da2880cfdbce24bc456f847f58bf48686eb37c2737c1930f962d3.
//
// Hyperion: event Dynamic(bytes indexed payload, string indexed note, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) WatchDynamic(opts *bind.WatchOpts, sink chan<- *EventEmitterDynamic, payload [][]byte, note []string) (event.Subscription, error) {

	var payloadRule []any
	for _, payloadItem := range payload {
		payloadRule = append(payloadRule, payloadItem)
	}
	var noteRule []any
	for _, noteItem := range note {
		noteRule = append(noteRule, noteItem)
	}

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Dynamic", payloadRule, noteRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterDynamic)
				if err := _EventEmitter.contract.UnpackLog(event, "Dynamic", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDynamic is a log parse operation binding the contract event 0x82c25909bdecbdd3ba8517cb2a592510ef2cf651e3599dafe4192e30d55e23de4e06b9b4698da2880cfdbce24bc456f847f58bf48686eb37c2737c1930f962d3.
//
// Hyperion: event Dynamic(bytes indexed payload, string indexed note, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) ParseDynamic(log types.Log) (*EventEmitterDynamic, error) {
	event := new(EventEmitterDynamic)
	if err := _EventEmitter.contract.UnpackLog(event, "Dynamic", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterFallbackCalledIterator is returned from FilterFallbackCalled and is used to iterate over the raw logs and unpacked data for FallbackCalled events raised by the EventEmitter contract.
type EventEmitterFallbackCalledIterator struct {
	Event *EventEmitterFallbackCalled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterFallbackCalledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterFallbackCalled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterFallbackCalled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterFallbackCalledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterFallbackCalledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterFallbackCalled represents a FallbackCalled event raised by the EventEmitter contract.
type EventEmitterFallbackCalled struct {
	Payload []byte
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFallbackCalled is a free log retrieval operation binding the contract event 0xaa9f3d92dd9b848c83161b2a30ac69955c3179a8cb951bac02ef95f1c6eab2627ef0b0bad7416015517f89355bb6acac34f1efbcb9683ad086675c42ad742ee4.
//
// Hyperion: event FallbackCalled(bytes payload, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) FilterFallbackCalled(opts *bind.FilterOpts) (*EventEmitterFallbackCalledIterator, error) {

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "FallbackCalled")
	if err != nil {
		return nil, err
	}
	return &EventEmitterFallbackCalledIterator{contract: _EventEmitter.contract, event: "FallbackCalled", logs: logs, sub: sub}, nil
}

// WatchFallbackCalled is a free log subscription operation binding the contract event 0xaa9f3d92dd9b848c83161b2a30ac69955c3179a8cb951bac02ef95f1c6eab2627ef0b0bad7416015517f89355bb6acac34f1efbcb9683ad086675c42ad742ee4.
//
// Hyperion: event FallbackCalled(bytes payload, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) WatchFallbackCalled(opts *bind.WatchOpts, sink chan<- *EventEmitterFallbackCalled) (event.Subscription, error) {

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "FallbackCalled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterFallbackCalled)
				if err := _EventEmitter.contract.UnpackLog(event, "FallbackCalled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFallbackCalled is a log parse operation binding the contract event 0xaa9f3d92dd9b848c83161b2a30ac69955c3179a8cb951bac02ef95f1c6eab2627ef0b0bad7416015517f89355bb6acac34f1efbcb9683ad086675c42ad742ee4.
//
// Hyperion: event FallbackCalled(bytes payload, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) ParseFallbackCalled(log types.Log) (*EventEmitterFallbackCalled, error) {
	event := new(EventEmitterFallbackCalled)
	if err := _EventEmitter.contract.UnpackLog(event, "FallbackCalled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterFunctionObservedIterator is returned from FilterFunctionObserved and is used to iterate over the raw logs and unpacked data for FunctionObserved events raised by the EventEmitter contract.
type EventEmitterFunctionObservedIterator struct {
	Event *EventEmitterFunctionObserved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterFunctionObservedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterFunctionObserved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterFunctionObserved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterFunctionObservedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterFunctionObservedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterFunctionObserved represents a FunctionObserved event raised by the EventEmitter contract.
type EventEmitterFunctionObserved struct {
	IndexedCallback common.Hash512
	Callback        [68]byte
	Result          *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterFunctionObserved is a free log retrieval operation binding the contract event 0x2800065b3a683a11db516d737eebdbfde31143a1215db8309ed99d618397eea79367015fb8f7be42ee21cbec962a31ea7c66a4e6634e1ec07b1732cea9f20176.
//
// Hyperion: event FunctionObserved(function indexed indexedCallback, function callback, uint512 result)
func (_EventEmitter *EventEmitterFilterer) FilterFunctionObserved(opts *bind.FilterOpts, indexedCallback [][68]byte) (*EventEmitterFunctionObservedIterator, error) {

	var indexedCallbackRule []any
	for _, indexedCallbackItem := range indexedCallback {
		indexedCallbackRule = append(indexedCallbackRule, indexedCallbackItem)
	}

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "FunctionObserved", indexedCallbackRule)
	if err != nil {
		return nil, err
	}
	return &EventEmitterFunctionObservedIterator{contract: _EventEmitter.contract, event: "FunctionObserved", logs: logs, sub: sub}, nil
}

// WatchFunctionObserved is a free log subscription operation binding the contract event 0x2800065b3a683a11db516d737eebdbfde31143a1215db8309ed99d618397eea79367015fb8f7be42ee21cbec962a31ea7c66a4e6634e1ec07b1732cea9f20176.
//
// Hyperion: event FunctionObserved(function indexed indexedCallback, function callback, uint512 result)
func (_EventEmitter *EventEmitterFilterer) WatchFunctionObserved(opts *bind.WatchOpts, sink chan<- *EventEmitterFunctionObserved, indexedCallback [][68]byte) (event.Subscription, error) {

	var indexedCallbackRule []any
	for _, indexedCallbackItem := range indexedCallback {
		indexedCallbackRule = append(indexedCallbackRule, indexedCallbackItem)
	}

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "FunctionObserved", indexedCallbackRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterFunctionObserved)
				if err := _EventEmitter.contract.UnpackLog(event, "FunctionObserved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFunctionObserved is a log parse operation binding the contract event 0x2800065b3a683a11db516d737eebdbfde31143a1215db8309ed99d618397eea79367015fb8f7be42ee21cbec962a31ea7c66a4e6634e1ec07b1732cea9f20176.
//
// Hyperion: event FunctionObserved(function indexed indexedCallback, function callback, uint512 result)
func (_EventEmitter *EventEmitterFilterer) ParseFunctionObserved(log types.Log) (*EventEmitterFunctionObserved, error) {
	event := new(EventEmitterFunctionObserved)
	if err := _EventEmitter.contract.UnpackLog(event, "FunctionObserved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterIndexedScalarsIterator is returned from FilterIndexedScalars and is used to iterate over the raw logs and unpacked data for IndexedScalars events raised by the EventEmitter contract.
type EventEmitterIndexedScalarsIterator struct {
	Event *EventEmitterIndexedScalars // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterIndexedScalarsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterIndexedScalars)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterIndexedScalars)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterIndexedScalarsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterIndexedScalarsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterIndexedScalars represents a IndexedScalars event raised by the EventEmitter contract.
type EventEmitterIndexedScalars struct {
	Flag  bool
	Code  [5]byte
	Delta int16
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterIndexedScalars is a free log retrieval operation binding the contract event 0x1a6d860874d13334ec39e0da5d02b556c9bc6c55e9f307d5f1256a8bac80ef452104ea5cca7fcdc787b886855cac50c1e6159cd175b295e7979bcacc535e10d2.
//
// Hyperion: event IndexedScalars(bool indexed flag, bytes5 indexed code, int16 indexed delta)
func (_EventEmitter *EventEmitterFilterer) FilterIndexedScalars(opts *bind.FilterOpts, flag []bool, code [][5]byte, delta []int16) (*EventEmitterIndexedScalarsIterator, error) {

	var flagRule []any
	for _, flagItem := range flag {
		flagRule = append(flagRule, flagItem)
	}
	var codeRule []any
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var deltaRule []any
	for _, deltaItem := range delta {
		deltaRule = append(deltaRule, deltaItem)
	}

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "IndexedScalars", flagRule, codeRule, deltaRule)
	if err != nil {
		return nil, err
	}
	return &EventEmitterIndexedScalarsIterator{contract: _EventEmitter.contract, event: "IndexedScalars", logs: logs, sub: sub}, nil
}

// WatchIndexedScalars is a free log subscription operation binding the contract event 0x1a6d860874d13334ec39e0da5d02b556c9bc6c55e9f307d5f1256a8bac80ef452104ea5cca7fcdc787b886855cac50c1e6159cd175b295e7979bcacc535e10d2.
//
// Hyperion: event IndexedScalars(bool indexed flag, bytes5 indexed code, int16 indexed delta)
func (_EventEmitter *EventEmitterFilterer) WatchIndexedScalars(opts *bind.WatchOpts, sink chan<- *EventEmitterIndexedScalars, flag []bool, code [][5]byte, delta []int16) (event.Subscription, error) {

	var flagRule []any
	for _, flagItem := range flag {
		flagRule = append(flagRule, flagItem)
	}
	var codeRule []any
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var deltaRule []any
	for _, deltaItem := range delta {
		deltaRule = append(deltaRule, deltaItem)
	}

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "IndexedScalars", flagRule, codeRule, deltaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterIndexedScalars)
				if err := _EventEmitter.contract.UnpackLog(event, "IndexedScalars", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseIndexedScalars is a log parse operation binding the contract event 0x1a6d860874d13334ec39e0da5d02b556c9bc6c55e9f307d5f1256a8bac80ef452104ea5cca7fcdc787b886855cac50c1e6159cd175b295e7979bcacc535e10d2.
//
// Hyperion: event IndexedScalars(bool indexed flag, bytes5 indexed code, int16 indexed delta)
func (_EventEmitter *EventEmitterFilterer) ParseIndexedScalars(log types.Log) (*EventEmitterIndexedScalars, error) {
	event := new(EventEmitterIndexedScalars)
	if err := _EventEmitter.contract.UnpackLog(event, "IndexedScalars", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterPaidIterator is returned from FilterPaid and is used to iterate over the raw logs and unpacked data for Paid events raised by the EventEmitter contract.
type EventEmitterPaidIterator struct {
	Event *EventEmitterPaid // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterPaid)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterPaid)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterPaid represents a Paid event raised by the EventEmitter contract.
type EventEmitterPaid struct {
	Sender common.Address
	Marker uint16
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPaid is a free log retrieval operation binding the contract event 0xa61e48a339d5a47fa52f0ae5ceb8d90a2dba80cfd26d610379f40047ade460af345b5190e57337c405a39169d633dc112e82875c6a66845c0c0944357d76931d.
//
// Hyperion: event Paid(address indexed sender, uint16 indexed marker, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) FilterPaid(opts *bind.FilterOpts, sender []common.Address, marker []uint16) (*EventEmitterPaidIterator, error) {

	var senderRule []any
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var markerRule []any
	for _, markerItem := range marker {
		markerRule = append(markerRule, markerItem)
	}

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Paid", senderRule, markerRule)
	if err != nil {
		return nil, err
	}
	return &EventEmitterPaidIterator{contract: _EventEmitter.contract, event: "Paid", logs: logs, sub: sub}, nil
}

// WatchPaid is a free log subscription operation binding the contract event 0xa61e48a339d5a47fa52f0ae5ceb8d90a2dba80cfd26d610379f40047ade460af345b5190e57337c405a39169d633dc112e82875c6a66845c0c0944357d76931d.
//
// Hyperion: event Paid(address indexed sender, uint16 indexed marker, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) WatchPaid(opts *bind.WatchOpts, sink chan<- *EventEmitterPaid, sender []common.Address, marker []uint16) (event.Subscription, error) {

	var senderRule []any
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var markerRule []any
	for _, markerItem := range marker {
		markerRule = append(markerRule, markerItem)
	}

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Paid", senderRule, markerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterPaid)
				if err := _EventEmitter.contract.UnpackLog(event, "Paid", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaid is a log parse operation binding the contract event 0xa61e48a339d5a47fa52f0ae5ceb8d90a2dba80cfd26d610379f40047ade460af345b5190e57337c405a39169d633dc112e82875c6a66845c0c0944357d76931d.
//
// Hyperion: event Paid(address indexed sender, uint16 indexed marker, uint512 amount)
func (_EventEmitter *EventEmitterFilterer) ParsePaid(log types.Log) (*EventEmitterPaid, error) {
	event := new(EventEmitterPaid)
	if err := _EventEmitter.contract.UnpackLog(event, "Paid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterReceivedIterator is returned from FilterReceived and is used to iterate over the raw logs and unpacked data for Received events raised by the EventEmitter contract.
type EventEmitterReceivedIterator struct {
	Event *EventEmitterReceived // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterReceivedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterReceived)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterReceived)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterReceivedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterReceivedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterReceived represents a Received event raised by the EventEmitter contract.
type EventEmitterReceived struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterReceived is a free log retrieval operation binding the contract event 0x107620523a781f3f64cf9f37b3ce79710303df5c374d99ebd20f91e794d27c85ed651213b1c70629c31016557dd6d2aea90c0edf51688ee6625280f1ae478b63.
//
// Hyperion: event Received(uint512 amount)
func (_EventEmitter *EventEmitterFilterer) FilterReceived(opts *bind.FilterOpts) (*EventEmitterReceivedIterator, error) {

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Received")
	if err != nil {
		return nil, err
	}
	return &EventEmitterReceivedIterator{contract: _EventEmitter.contract, event: "Received", logs: logs, sub: sub}, nil
}

// WatchReceived is a free log subscription operation binding the contract event 0x107620523a781f3f64cf9f37b3ce79710303df5c374d99ebd20f91e794d27c85ed651213b1c70629c31016557dd6d2aea90c0edf51688ee6625280f1ae478b63.
//
// Hyperion: event Received(uint512 amount)
func (_EventEmitter *EventEmitterFilterer) WatchReceived(opts *bind.WatchOpts, sink chan<- *EventEmitterReceived) (event.Subscription, error) {

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Received")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterReceived)
				if err := _EventEmitter.contract.UnpackLog(event, "Received", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseReceived is a log parse operation binding the contract event 0x107620523a781f3f64cf9f37b3ce79710303df5c374d99ebd20f91e794d27c85ed651213b1c70629c31016557dd6d2aea90c0edf51688ee6625280f1ae478b63.
//
// Hyperion: event Received(uint512 amount)
func (_EventEmitter *EventEmitterFilterer) ParseReceived(log types.Log) (*EventEmitterReceived, error) {
	event := new(EventEmitterReceived)
	if err := _EventEmitter.contract.UnpackLog(event, "Received", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterRecordSeenIterator is returned from FilterRecordSeen and is used to iterate over the raw logs and unpacked data for RecordSeen events raised by the EventEmitter contract.
type EventEmitterRecordSeenIterator struct {
	Event *EventEmitterRecordSeen // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterRecordSeenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterRecordSeen)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterRecordSeen)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterRecordSeenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterRecordSeenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterRecordSeen represents a RecordSeen event raised by the EventEmitter contract.
type EventEmitterRecordSeen struct {
	Record EventEmitterRecord
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRecordSeen is a free log retrieval operation binding the contract event 0x75eb1e32dfca0234457c4fdddfaa27bf2e5147d8344e2426189a01c99d011031536e3e6aa6b787bce1cefee3fb901c8f2be4c12542234b2d8e508fc96ca24848.
//
// Hyperion: event RecordSeen((uint512,address,bytes64) indexed record)
func (_EventEmitter *EventEmitterFilterer) FilterRecordSeen(opts *bind.FilterOpts, record []EventEmitterRecord) (*EventEmitterRecordSeenIterator, error) {

	var recordRule []any
	for _, recordItem := range record {
		recordRule = append(recordRule, recordItem)
	}

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "RecordSeen", recordRule)
	if err != nil {
		return nil, err
	}
	return &EventEmitterRecordSeenIterator{contract: _EventEmitter.contract, event: "RecordSeen", logs: logs, sub: sub}, nil
}

// WatchRecordSeen is a free log subscription operation binding the contract event 0x75eb1e32dfca0234457c4fdddfaa27bf2e5147d8344e2426189a01c99d011031536e3e6aa6b787bce1cefee3fb901c8f2be4c12542234b2d8e508fc96ca24848.
//
// Hyperion: event RecordSeen((uint512,address,bytes64) indexed record)
func (_EventEmitter *EventEmitterFilterer) WatchRecordSeen(opts *bind.WatchOpts, sink chan<- *EventEmitterRecordSeen, record []EventEmitterRecord) (event.Subscription, error) {

	var recordRule []any
	for _, recordItem := range record {
		recordRule = append(recordRule, recordItem)
	}

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "RecordSeen", recordRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterRecordSeen)
				if err := _EventEmitter.contract.UnpackLog(event, "RecordSeen", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRecordSeen is a log parse operation binding the contract event 0x75eb1e32dfca0234457c4fdddfaa27bf2e5147d8344e2426189a01c99d011031536e3e6aa6b787bce1cefee3fb901c8f2be4c12542234b2d8e508fc96ca24848.
//
// Hyperion: event RecordSeen((uint512,address,bytes64) indexed record)
func (_EventEmitter *EventEmitterFilterer) ParseRecordSeen(log types.Log) (*EventEmitterRecordSeen, error) {
	event := new(EventEmitterRecordSeen)
	if err := _EventEmitter.contract.UnpackLog(event, "RecordSeen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterStoredIterator is returned from FilterStored and is used to iterate over the raw logs and unpacked data for Stored events raised by the EventEmitter contract.
type EventEmitterStoredIterator struct {
	Event *EventEmitterStored // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterStoredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterStored)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterStored)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterStoredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterStoredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterStored represents a Stored event raised by the EventEmitter contract.
type EventEmitterStored struct {
	Recipient common.Address
	Amount    *big.Int
	Delta     *big.Int
	Tag       [64]byte
	Payload   []byte
	Note      string
	Enabled   bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStored is a free log retrieval operation binding the contract event 0xc026b5100c0294ba838e25491f6c1d5cb7c0e16dc46ae5010fc1e57c054466abeb26711af204ee796cf1eba4294b66eeb40dd344a8242e981918e588e34ebd0a.
//
// Hyperion: event Stored(address indexed recipient, uint512 indexed amount, int512 indexed delta, bytes64 tag, bytes payload, string note, bool enabled)
func (_EventEmitter *EventEmitterFilterer) FilterStored(opts *bind.FilterOpts, recipient []common.Address, amount []*big.Int, delta []*big.Int) (*EventEmitterStoredIterator, error) {

	var recipientRule []any
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var amountRule []any
	for _, amountItem := range amount {
		amountRule = append(amountRule, amountItem)
	}
	var deltaRule []any
	for _, deltaItem := range delta {
		deltaRule = append(deltaRule, deltaItem)
	}

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Stored", recipientRule, amountRule, deltaRule)
	if err != nil {
		return nil, err
	}
	return &EventEmitterStoredIterator{contract: _EventEmitter.contract, event: "Stored", logs: logs, sub: sub}, nil
}

// WatchStored is a free log subscription operation binding the contract event 0xc026b5100c0294ba838e25491f6c1d5cb7c0e16dc46ae5010fc1e57c054466abeb26711af204ee796cf1eba4294b66eeb40dd344a8242e981918e588e34ebd0a.
//
// Hyperion: event Stored(address indexed recipient, uint512 indexed amount, int512 indexed delta, bytes64 tag, bytes payload, string note, bool enabled)
func (_EventEmitter *EventEmitterFilterer) WatchStored(opts *bind.WatchOpts, sink chan<- *EventEmitterStored, recipient []common.Address, amount []*big.Int, delta []*big.Int) (event.Subscription, error) {

	var recipientRule []any
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var amountRule []any
	for _, amountItem := range amount {
		amountRule = append(amountRule, amountItem)
	}
	var deltaRule []any
	for _, deltaItem := range delta {
		deltaRule = append(deltaRule, deltaItem)
	}

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Stored", recipientRule, amountRule, deltaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterStored)
				if err := _EventEmitter.contract.UnpackLog(event, "Stored", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStored is a log parse operation binding the contract event 0xc026b5100c0294ba838e25491f6c1d5cb7c0e16dc46ae5010fc1e57c054466abeb26711af204ee796cf1eba4294b66eeb40dd344a8242e981918e588e34ebd0a.
//
// Hyperion: event Stored(address indexed recipient, uint512 indexed amount, int512 indexed delta, bytes64 tag, bytes payload, string note, bool enabled)
func (_EventEmitter *EventEmitterFilterer) ParseStored(log types.Log) (*EventEmitterStored, error) {
	event := new(EventEmitterStored)
	if err := _EventEmitter.contract.UnpackLog(event, "Stored", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterTransformedIterator is returned from FilterTransformed and is used to iterate over the raw logs and unpacked data for Transformed events raised by the EventEmitter contract.
type EventEmitterTransformedIterator struct {
	Event *EventEmitterTransformed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterTransformedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterTransformed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterTransformed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterTransformedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterTransformedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterTransformed represents a Transformed event raised by the EventEmitter contract.
type EventEmitterTransformed struct {
	Value uint16
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransformed is a free log retrieval operation binding the contract event 0x82eb6e6140210274157ff39a445a5d71ca3d56bea4d1df5bcec436712ed2b6270e6fbdff690558fa83061faafc40f08a9551f1d3d2f6bad0c140a973949029e4.
//
// Hyperion: event Transformed(uint16 value)
func (_EventEmitter *EventEmitterFilterer) FilterTransformed(opts *bind.FilterOpts) (*EventEmitterTransformedIterator, error) {

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Transformed")
	if err != nil {
		return nil, err
	}
	return &EventEmitterTransformedIterator{contract: _EventEmitter.contract, event: "Transformed", logs: logs, sub: sub}, nil
}

// WatchTransformed is a free log subscription operation binding the contract event 0x82eb6e6140210274157ff39a445a5d71ca3d56bea4d1df5bcec436712ed2b6270e6fbdff690558fa83061faafc40f08a9551f1d3d2f6bad0c140a973949029e4.
//
// Hyperion: event Transformed(uint16 value)
func (_EventEmitter *EventEmitterFilterer) WatchTransformed(opts *bind.WatchOpts, sink chan<- *EventEmitterTransformed) (event.Subscription, error) {

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Transformed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterTransformed)
				if err := _EventEmitter.contract.UnpackLog(event, "Transformed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransformed is a log parse operation binding the contract event 0x82eb6e6140210274157ff39a445a5d71ca3d56bea4d1df5bcec436712ed2b6270e6fbdff690558fa83061faafc40f08a9551f1d3d2f6bad0c140a973949029e4.
//
// Hyperion: event Transformed(uint16 value)
func (_EventEmitter *EventEmitterFilterer) ParseTransformed(log types.Log) (*EventEmitterTransformed, error) {
	event := new(EventEmitterTransformed)
	if err := _EventEmitter.contract.UnpackLog(event, "Transformed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventEmitterTransformed0Iterator is returned from FilterTransformed0 and is used to iterate over the raw logs and unpacked data for Transformed0 events raised by the EventEmitter contract.
type EventEmitterTransformed0Iterator struct {
	Event *EventEmitterTransformed0 // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log   // Log channel receiving the found contract events
	sub  qrl.Subscription // Subscription for errors, completion and termination
	done bool             // Whether the subscription completed delivering logs
	fail error            // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EventEmitterTransformed0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventEmitterTransformed0)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EventEmitterTransformed0)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EventEmitterTransformed0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventEmitterTransformed0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventEmitterTransformed0 represents a Transformed0 event raised by the EventEmitter contract.
type EventEmitterTransformed0 struct {
	Value string
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransformed0 is a free log retrieval operation binding the contract event 0xb9547694bf04aeaf154c8f6ce80d7262d0a7db66a6270eee53e51ed897498a267acf6a0c2ffcc70471502f3b19a133a7ac83f6d1e86cd863c89455824cec9ad2.
//
// Hyperion: event Transformed(string value)
func (_EventEmitter *EventEmitterFilterer) FilterTransformed0(opts *bind.FilterOpts) (*EventEmitterTransformed0Iterator, error) {

	logs, sub, err := _EventEmitter.contract.FilterLogs(opts, "Transformed0")
	if err != nil {
		return nil, err
	}
	return &EventEmitterTransformed0Iterator{contract: _EventEmitter.contract, event: "Transformed0", logs: logs, sub: sub}, nil
}

// WatchTransformed0 is a free log subscription operation binding the contract event 0xb9547694bf04aeaf154c8f6ce80d7262d0a7db66a6270eee53e51ed897498a267acf6a0c2ffcc70471502f3b19a133a7ac83f6d1e86cd863c89455824cec9ad2.
//
// Hyperion: event Transformed(string value)
func (_EventEmitter *EventEmitterFilterer) WatchTransformed0(opts *bind.WatchOpts, sink chan<- *EventEmitterTransformed0) (event.Subscription, error) {

	logs, sub, err := _EventEmitter.contract.WatchLogs(opts, "Transformed0")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventEmitterTransformed0)
				if err := _EventEmitter.contract.UnpackLog(event, "Transformed0", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransformed0 is a log parse operation binding the contract event 0xb9547694bf04aeaf154c8f6ce80d7262d0a7db66a6270eee53e51ed897498a267acf6a0c2ffcc70471502f3b19a133a7ac83f6d1e86cd863c89455824cec9ad2.
//
// Hyperion: event Transformed(string value)
func (_EventEmitter *EventEmitterFilterer) ParseTransformed0(log types.Log) (*EventEmitterTransformed0, error) {
	event := new(EventEmitterTransformed0)
	if err := _EventEmitter.contract.UnpackLog(event, "Transformed0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Math512MetaData contains all meta data concerning the Math512 contract.
var Math512MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"}],\"name\":\"plusOne\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	Bin: "0x60ca6100355fa2a2a239a0515f1a609f146100285763137f82bd6101e01b5f525f60045260445ffd5b30600152609fa153a2a1f3fe9f000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000003014610100608052600436106060575f356101e01ca06310482102146064575b5fa0fd5b6073606f3660046095565b6085565b608051b0a152604001608051a0b103b0f35b5f608fa2600160ab565bb2b15050565b5f6040a2a403121560a4575fa0fd5b5035b1b050565ba0a201a0a21115608f5763137f82bd6101e01b5f52601160045260445ffd",
}

// Math512ABI is the input ABI used to generate the binding from.
// Deprecated: Use Math512MetaData.ABI instead.
var Math512ABI = Math512MetaData.ABI

// Math512Bin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use Math512MetaData.Bin instead.
var Math512Bin = Math512MetaData.Bin

// DeployMath512 deploys a new QRL contract, binding an instance of Math512 to it.
func DeployMath512(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Math512, error) {
	parsed, err := Math512MetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(Math512Bin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Math512{Math512Caller: Math512Caller{contract: contract}, Math512Transactor: Math512Transactor{contract: contract}, Math512Filterer: Math512Filterer{contract: contract}}, nil
}

// Math512 is an auto generated Go binding around a QRL contract.
type Math512 struct {
	Math512Caller     // Read-only binding to the contract
	Math512Transactor // Write-only binding to the contract
	Math512Filterer   // Log filterer for contract events
}

// Math512Caller is an auto generated read-only Go binding around a QRL contract.
type Math512Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Math512Transactor is an auto generated write-only Go binding around a QRL contract.
type Math512Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Math512Filterer is an auto generated log filtering Go binding around a QRL contract events.
type Math512Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Math512Session is an auto generated Go binding around a QRL contract,
// with pre-set call and transact options.
type Math512Session struct {
	Contract     *Math512          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// Math512CallerSession is an auto generated read-only Go binding around a QRL contract,
// with pre-set call options.
type Math512CallerSession struct {
	Contract *Math512Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// Math512TransactorSession is an auto generated write-only Go binding around a QRL contract,
// with pre-set transact options.
type Math512TransactorSession struct {
	Contract     *Math512Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// Math512Raw is an auto generated low-level Go binding around a QRL contract.
type Math512Raw struct {
	Contract *Math512 // Generic contract binding to access the raw methods on
}

// Math512CallerRaw is an auto generated low-level read-only Go binding around a QRL contract.
type Math512CallerRaw struct {
	Contract *Math512Caller // Generic read-only contract binding to access the raw methods on
}

// Math512TransactorRaw is an auto generated low-level write-only Go binding around a QRL contract.
type Math512TransactorRaw struct {
	Contract *Math512Transactor // Generic write-only contract binding to access the raw methods on
}

// NewMath512 creates a new instance of Math512, bound to a specific deployed contract.
func NewMath512(address common.Address, backend bind.ContractBackend) (*Math512, error) {
	contract, err := bindMath512(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Math512{Math512Caller: Math512Caller{contract: contract}, Math512Transactor: Math512Transactor{contract: contract}, Math512Filterer: Math512Filterer{contract: contract}}, nil
}

// NewMath512Caller creates a new read-only instance of Math512, bound to a specific deployed contract.
func NewMath512Caller(address common.Address, caller bind.ContractCaller) (*Math512Caller, error) {
	contract, err := bindMath512(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &Math512Caller{contract: contract}, nil
}

// NewMath512Transactor creates a new write-only instance of Math512, bound to a specific deployed contract.
func NewMath512Transactor(address common.Address, transactor bind.ContractTransactor) (*Math512Transactor, error) {
	contract, err := bindMath512(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &Math512Transactor{contract: contract}, nil
}

// NewMath512Filterer creates a new log filterer instance of Math512, bound to a specific deployed contract.
func NewMath512Filterer(address common.Address, filterer bind.ContractFilterer) (*Math512Filterer, error) {
	contract, err := bindMath512(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &Math512Filterer{contract: contract}, nil
}

// bindMath512 binds a generic wrapper to an already deployed contract.
func bindMath512(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := Math512MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Math512 *Math512Raw) Call(opts *bind.CallOpts, result *[]any, method string, params ...any) error {
	return _Math512.Contract.Math512Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Math512 *Math512Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Math512.Contract.Math512Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Math512 *Math512Raw) Transact(opts *bind.TransactOpts, method string, params ...any) (*types.Transaction, error) {
	return _Math512.Contract.Math512Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Math512 *Math512CallerRaw) Call(opts *bind.CallOpts, result *[]any, method string, params ...any) error {
	return _Math512.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Math512 *Math512TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Math512.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Math512 *Math512TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...any) (*types.Transaction, error) {
	return _Math512.Contract.contract.Transact(opts, method, params...)
}

// PlusOne is a free data retrieval call binding the contract method 0x10482102.
//
// Hyperion: function plusOne(uint512 value) pure returns(uint512)
func (_Math512 *Math512Caller) PlusOne(opts *bind.CallOpts, value *big.Int) (*big.Int, error) {
	var out []any
	err := _Math512.contract.Call(opts, &out, "plusOne", value)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PlusOne is a free data retrieval call binding the contract method 0x10482102.
//
// Hyperion: function plusOne(uint512 value) pure returns(uint512)
func (_Math512 *Math512Session) PlusOne(value *big.Int) (*big.Int, error) {
	return _Math512.Contract.PlusOne(&_Math512.CallOpts, value)
}

// PlusOne is a free data retrieval call binding the contract method 0x10482102.
//
// Hyperion: function plusOne(uint512 value) pure returns(uint512)
func (_Math512 *Math512CallerSession) PlusOne(value *big.Int) (*big.Int, error) {
	return _Math512.Contract.PlusOne(&_Math512.CallOpts, value)
}
