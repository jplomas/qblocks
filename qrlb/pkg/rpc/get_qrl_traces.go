// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package rpc

import (
	"fmt"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/rpc/query"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

type qrlCallFrame struct {
	Type    string
	From    base.Address
	To      base.Address
	Gas     base.Gas
	GasUsed base.Gas
	Value   base.Wei
	Input   string
	Output  string
	Error   string
	Calls   []qrlCallFrame
}

func (conn *Connection) getQRLBlockTraces(bn base.Blknum) ([]types.Trace, error) {
	block, err := conn.GetBlockHeaderByNumber(bn)
	if err != nil {
		return nil, err
	}
	results, err := query.Query[[]struct {
		Hash   base.Hash `json:"txHash"`
		Result *qrlCallFrame
		Error  string
	}](conn.Chain, "debug_traceBlockByHash", query.Params{block.Hash, map[string]string{"tracer": "callTracer"}})
	if err != nil {
		return nil, err
	}
	if len(*results) != len(block.Transactions) {
		return nil, fmt.Errorf("block %d: QRL trace count does not match transaction count", block.BlockNumber)
	}
	traces := []types.Trace{}
	for i, result := range *results {
		if result.Error != "" || result.Result == nil || result.Hash != base.HexToHash(block.Transactions[i]) {
			return nil, fmt.Errorf("block %d transaction %d: invalid QRL trace: %s", block.BlockNumber, i, result.Error)
		}
		trace := types.Trace{
			BlockHash: block.Hash, BlockNumber: block.BlockNumber, Timestamp: block.Timestamp,
			TransactionHash: result.Hash, TransactionIndex: base.Txnum(i), TransactionPosition: base.Txnum(i),
		}
		start := len(traces)
		result.Result.appendTraces(&traces, trace, []uint64{}, start)
	}
	return traces, nil
}

func (frame *qrlCallFrame) appendTraces(traces *[]types.Trace, trace types.Trace, path []uint64, start int) {
	trace.TraceAddress = path
	trace.TraceIndex = base.Tracenum(len(*traces) - start)
	trace.Subtraces = uint64(len(frame.Calls))
	trace.Error = frame.Error
	trace.Action = &types.TraceAction{From: frame.From, To: frame.To, Gas: frame.Gas, Value: frame.Value}
	trace.Result = &types.TraceResult{GasUsed: frame.GasUsed}
	switch frame.Type {
	case "CREATE", "CREATE2":
		trace.TraceType = "create"
		trace.Action.Init = frame.Input
		trace.Action.To = base.ZeroAddr
		if frame.Error == "" {
			trace.Result.Address = frame.To
			trace.Result.Code = frame.Output
		}
	case "SELFDESTRUCT":
		trace.TraceType = "suicide"
		trace.Action.Address = frame.From
		trace.Action.SelfDestructed = frame.From
		trace.Action.RefundAddress = frame.To
		trace.Action.Balance = frame.Value
	default:
		trace.TraceType = "call"
		trace.Action.CallType = strings.ToLower(frame.Type)
		trace.Action.Input = frame.Input
		trace.Result.Output = frame.Output
	}
	*traces = append(*traces, trace)
	for i := range frame.Calls {
		childPath := append(append([]uint64{}, path...), uint64(i))
		frame.Calls[i].appendTraces(traces, trace, childPath, start)
	}
}
