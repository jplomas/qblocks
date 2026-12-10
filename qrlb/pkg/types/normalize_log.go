// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package types

import (
	"errors"
	"fmt"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/topics"
)

var ErrNormalization = errors.New("normalization error")

func NormalizeKnownLogs(log *Log) (*Log, error) {
	if len(log.Topics) == 0 {
		return log, fmt.Errorf("log has no topics: %w", ErrNormalization)
	}

	if !topics.KnownTopics[log.Topics[0]] {
		return log, fmt.Errorf("unrecognized transfer type: %w", ErrNormalization)
	}

	var from, to base.Address
	var value *base.Wei
	var data = strings.TrimPrefix(log.Data, "0x")
	wordHexSize := len(log.Topics[0].Bytes()) * 2

	if len(log.Topics) == 4 {
		// This is an NFT Transfer...
		return log, nil

	} else if len(log.Topics) == 3 {
		// A normal, every day Transfer. Assume the two indexed parameters are the addresses.
		from = base.HexToAddress(log.Topics[1].Hex())
		to = base.HexToAddress(log.Topics[2].Hex())
		value = base.HexToWei(log.Data)

	} else if len(log.Topics) == 2 {
		// Handle a second format -- neither to is not indexed.
		if len(data) < 2*wordHexSize {
			return log, fmt.Errorf("data length too short for two-value format in log %v: %w", log, ErrNormalization)
		}
		from = base.HexToAddress(log.Topics[1].Hex())
		to = base.HexToAddress("0x" + data[:wordHexSize])
		value = base.HexToWei("0x" + string(data[wordHexSize:2*wordHexSize]))

	} else if len(log.Topics) == 1 {
		// Handle a third format -- neither form or to are indexed.
		if len(data) < 3*wordHexSize {
			return log, fmt.Errorf("data length too short for three-value format in log %v: %w", log, ErrNormalization)
		}
		from = base.HexToAddress("0x" + data[:wordHexSize])
		to = base.HexToAddress("0x" + data[wordHexSize:2*wordHexSize])
		value = base.HexToWei("0x" + data[2*wordHexSize:3*wordHexSize])

	} else {
		return log, fmt.Errorf("unrecognized event log format: %w", ErrNormalization)
	}

	newLog := *log
	newLog.Topics = []base.Hash{
		log.Topics[0], base.HexToHash(fmt.Sprintf("0x%0*x", wordHexSize, from.Bytes())),
		base.HexToHash(fmt.Sprintf("0x%0*x", wordHexSize, to.Bytes())),
	}
	newLog.Data = fmt.Sprintf("0x%0*s", wordHexSize, value.Text(16))

	return &newLog, nil
}
