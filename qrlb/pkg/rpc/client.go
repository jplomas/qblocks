// Copyright 2021 The TrueBlocks Authors. All rights reserved.
// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.
// Use of this source code is governed by a license that can
// be found in the LICENSE file.

package rpc

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/config"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/logger"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/rpc/query"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/qrlclient"
)

// GetClientVersion returns the version of the client
func (conn *Connection) GetClientVersion() (version string, err error) {
	// TODO: C++ code used to cache version info
	method := "web3_clientVersion"
	params := query.Params{}

	if version, err := query.Query[string](conn.Chain, method, params); err != nil {
		return "", err
	} else {
		return *version, nil
	}
}

// GetClientIDs returns both chainId and networkId from the node
func (conn *Connection) GetClientIDs() (uint64, uint64, error) {
	if conn.isQRL() {
		chainID, err := query.Query[hexutil.Uint64](conn.Chain, "eth_chainId", query.Params{})
		if err != nil {
			return 0, 0, err
		}
		version, err := query.Query[string](conn.Chain, "net_version", query.Params{})
		if err != nil {
			return uint64(*chainID), 0, err
		}
		networkID, err := strconv.ParseUint(*version, 10, 64)
		return uint64(*chainID), networkID, err
	}
	if ec, err := conn.getClient(); err != nil {
		return 0, 0, err
	} else {
		defer ec.Close()

		ch, err := ec.ChainID(context.Background())
		if err != nil {
			return 0, 0, err
		}

		n, err := ec.NetworkID(context.Background())
		if err != nil {
			return ch.Uint64(), 0, err
		}

		return ch.Uint64(), n.Uint64(), nil
	}
}

// GetLatestBlockNumber returns the block number at the front of the chain (i.e. latest)
func (conn *Connection) GetLatestBlockNumber() base.Blknum {
	if conn.isQRL() {
		bn, err := query.Query[hexutil.Uint64](conn.Chain, "eth_blockNumber", query.Params{})
		if err != nil {
			logger.Error("Could not connect to RPC client", err)
			return 0
		}
		return base.Blknum(*bn)
	}
	if ec, err := conn.getClient(); err != nil {
		logger.Error("Could not connect to RPC client", err)
		return 0
	} else {
		defer ec.Close()

		bn, err := ec.BlockNumber(context.Background())
		if err != nil {
			logger.Error("Could not connect to RPC client", err)
			return 0
		}
		return base.Blknum(bn)
	}
}

// TODO: this looks weird, but before we were creating and deleting the client with every call which
// TODO: overran the number of TPC connection the OS would create (on a Mac). Since then, we now
// TODO: open the connection once and just use it allowing the operating system to clean it up
var clientMutex sync.Mutex
var perProviderClientMap = map[string]*qrlclient.Client{}

func (conn *Connection) getClient() (*qrlclient.Client, error) {
	provider := config.GetChain(conn.Chain).GetRpcProvider()
	if provider == "" || provider == "https://" {
		var noProvider = `

  Warning: The RPC server ([{PROVIDER}]) was not available. Either start it, or edit the rpcProvider
  value in the file [{FILE}]. Quitting...
`
		msg := noProvider
		msg = strings.ReplaceAll(msg, "[{PROVIDER}]", provider)
		msg = strings.ReplaceAll(msg, "[{FILE}]", config.PathToConfigFile())
		msg = strings.ReplaceAll(msg, "https://", "<empty>")
		return nil, fmt.Errorf("%s", msg)
	}

	clientMutex.Lock()
	defer clientMutex.Unlock()

	if perProviderClientMap[provider] == nil {
		ec, err := qrlclient.Dial(provider)
		if err != nil || ec == nil {
			logger.Panic("Missdial("+provider+"):", err)
		}
		perProviderClientMap[provider] = ec
	}
	return perProviderClientMap[provider], nil
}
