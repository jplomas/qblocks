// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package articulate

import (
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/topics"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

// parseTransferEvent converts a normalized transfer log to a Function
func parseTransferEvent(log *types.Log) *types.Function {
	amount := log.Data
	if len(log.Topics) == 4 {
		amount = log.Topics[3].Hex()
	}
	return &types.Function{
		Name:         "Transfer",
		FunctionType: "event",
		Encoding:     log.Topics[0].Hex(),
		Inputs: []types.Parameter{
			{
				Name:          "_from",
				ParameterType: "address",
				Value:         base.HexToAddress(log.Topics[1].Hex()).String(),
			},
			{
				Name:          "_to",
				ParameterType: "address",
				Value:         base.HexToAddress(log.Topics[2].Hex()).String(),
			},
			{
				Name:          "_amount",
				ParameterType: "uint256",
				Value:         base.HexToWei(amount).String(),
			},
		},
	}
}

// parseEnsTransferEvent converts a normalized transfer log to a Function
func parseEnsTransferEvent(log *types.Log) *types.Function {
	return &types.Function{
		Name:         "Transfer",
		FunctionType: "event",
		Encoding:     topics.EnsTransferTopic.Hex(),
		Inputs: []types.Parameter{
			{
				Name:          "_node",
				ParameterType: "bytes32",
				Value:         base.HexToAddress(log.Topics[1].Hex()).String(),
			},
			{
				Name:          "_owner",
				ParameterType: "address",
				Value:         log.Data,
			},
		},
	}
}

// parseApprovalEvent converts a normalized transfer log to a Function
func parseApprovalEvent(log *types.Log) *types.Function {
	return &types.Function{
		Name:         "Approval",
		FunctionType: "event",
		Encoding:     log.Topics[0].Hex(),
		Inputs: []types.Parameter{
			{
				Name:          "_owner",
				ParameterType: "address",
				Value:         base.HexToAddress(log.Topics[1].Hex()).String(),
			},
			{
				Name:          "_spender",
				ParameterType: "address",
				Value:         base.HexToAddress(log.Topics[2].Hex()).String(),
			},
			{
				Name:          "_amount",
				ParameterType: "uint256",
				Value:         log.Data,
			},
		},
	}
}
