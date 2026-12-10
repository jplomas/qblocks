// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package articulate

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/decode"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
	"github.com/theQRL/go-qrl/accounts/abi"
	"github.com/theQRL/go-qrl/common"
)

func ArticulateFunction(function *types.Function, inputData string, outputData string) (err error) {
	abiMethod, err := function.GetAbiMethod()
	if err != nil {
		return
	}

	if len(inputData) > 0 {
		if err = articulateArguments(abiMethod.Inputs, inputData, nil, function.Inputs); err != nil {
			return fmt.Errorf("error processing inputs of %s: %w", abiMethod.Sig, err)
		}
	}

	if len(outputData) > 0 {
		if err = articulateArguments(abiMethod.Outputs, outputData, nil, function.Outputs); err != nil {
			return fmt.Errorf("error processing output of %s: %w", abiMethod.Sig, err)
		}
	}

	return
}

func articulateArguments(args abi.Arguments, data string, topics []base.Hash, parameters []types.Parameter) error {
	dataBytes, err := hex.DecodeString(data)
	if err != nil {
		return err
	}
	if len(parameters) != len(args) {
		return fmt.Errorf("ABI describes %d arguments but result has %d parameters", len(args), len(parameters))
	}
	unpacked, err := args.Unpack(dataBytes)
	if err != nil {
		return fmt.Errorf("error unpacking arguments: %w", err)
	}
	valuePosition, topicPosition := 0, 1
	for index, arg := range args {
		var value any
		if arg.Indexed {
			if topicPosition >= len(topics) {
				return fmt.Errorf("missing topic for indexed argument %d", index)
			}
			topic, err := common.ParseLogTopic(topics[topicPosition].Hex())
			if err != nil {
				return err
			}
			topicPosition++
			decoded := make(map[string]any, 1)
			if err := abi.ParseTopicsIntoMap(decoded, abi.Arguments{arg}, []common.LogTopic{topic}); err != nil {
				return err
			}
			value = decoded[arg.Name]
			if hash, ok := value.(common.LogTopic); ok {
				parameters[index].Value = hash.Hex()
				continue
			}
			if hash, ok := value.(common.Hash512); ok {
				parameters[index].Value = hash.Hex()
				continue
			}
		} else {
			value = unpacked[valuePosition]
			valuePosition++
		}
		normalized, err := formatValue(&arg.Type, value)
		if err != nil {
			return err
		}
		parameters[index].Value = normalized
	}
	return nil
}

func formatValue(argType *abi.Type, value any) (result any, err error) {
	switch argType.T {
	case abi.TupleTy:
		tuple := reflect.ValueOf(value)
		numField := tuple.NumField()
		articulatedTuple := make(map[string]any, numField)
		for i := 0; i < numField; i++ {
			fieldValue := tuple.Field(i).Interface()
			itemAbiType := argType.TupleElems[i]
			articulatedItem, err := formatValue(itemAbiType, fieldValue)
			if err != nil {
				return "", nil
			}
			articulatedTuple[argType.TupleRawNames[i]] = articulatedItem
		}
		return articulatedTuple, nil
	case abi.ArrayTy:
		fallthrough
	case abi.SliceTy:
		slice := reflect.ValueOf(value)
		articulatedSlice := make([]any, 0, slice.Len())
		for i := 0; i < slice.Len(); i++ {
			item := slice.Index(i).Interface()
			articulatedItem, err := formatValue(argType.Elem, item)
			if err != nil {
				return "", err
			}
			articulatedSlice = append(articulatedSlice, articulatedItem)
		}
		result = articulatedSlice
	case abi.StringTy:
		strValue, ok := value.(string)
		if ok {
			return decode.SanitizeString(strValue), nil
		}
		fallthrough
	case abi.IntTy, abi.UintTy:
		// Because values coming from Ethereum can exceed JSON maximum safe integer, we
		// return all numbers as strings.
		// We could return numbers or strings depending on whether or not the value is safe,
		// but the consumer would then have to check the type of returned value first and only
		// then try to interpret the actual value.
		// In at least some languages, strings can be used to create big Int equivalents, so
		// using strings only should make it easier for the consumers.
		result = fmt.Sprint(value)
	case abi.BoolTy:
		result = value
	case abi.BytesTy:
		result = fmt.Sprintf("0x%x", value)
	case abi.FunctionTy:
		result = fmt.Sprintf("0x%x", value)
	case abi.FixedBytesTy:
		result = articulateFixedBytes(argType, value)
	case abi.AddressTy:
		addr, ok := value.(common.Address)
		if !ok {
			result = fmt.Sprint(value)
			return
		}
		ourAddr := base.HexToAddress(addr.Hex())
		result = ourAddr.Hex()
	case abi.HashTy:
		result = strings.ToLower(fmt.Sprint(value))
	default:
		return "", fmt.Errorf("cannot cast type %s", argType.String())
	}

	return
}

func articulateFixedBytes(abiType *abi.Type, data any) string {
	addressLike, ok := data.([20]byte)
	if ok && abiType.Size == 20 {
		addr := base.BytesToAddress(addressLike[:])
		return addr.Hex()
	}

	hashLike, ok := data.([32]byte)
	if ok && abiType.Size == 32 {
		hash := base.BytesToHash(hashLike[:])
		articulated, ok := decode.ArticulateString(hash.Hex())
		if ok {
			return articulated
		}
		return hash.Hex()
	}

	return fmt.Sprintf("0x%x", data)
}
