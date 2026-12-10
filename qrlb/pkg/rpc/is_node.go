// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package rpc

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/config"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/file"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/logger"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/prefunds"
)

// TODO: Some of this code may be chain-specific - for example,
// some chains have no pre-allocation.

// IsNodeArchive tries to return true if the node is an archive
// node with the following caveteat: we assume that the node has
// been initialized with a pre-allocation. This is a reasonable
// assumption for most chains, but not all. For example, if a
// chain does not have a pre-allocation, this function will return
// false, when in fact the node may be an archive node.
func (conn *Connection) IsNodeArchive() bool {
	thePath := filepath.Join(config.MustGetPathToChainConfig(conn.Chain), "allocs.csv")
	if !file.FileExists(thePath) {
		logger.Warn("No pre-allocation file found at", thePath, "assuming an archive node")
		return true
	}
	largest, err := prefunds.GetLargestPrefund(conn.Chain, thePath)
	if err != nil {
		return false
	}

	bal, err := conn.getBalanceAt(largest.Address, 0)
	if err != nil {
		return false
	}

	return bal.Cmp(&largest.Balance) == 0
}

// IsNodeTracing probes the current QRL head unless a block was explicitly configured.
// Historical state availability is checked when a historical trace is requested.
func (conn *Connection) IsNodeTracing() (error, bool) {
	block := base.Blknum(base.NOPOSN)
	varName := "TB_" + strings.ToUpper(conn.Chain) + "_FIRSTTRACE"
	if configured := os.Getenv(varName); configured != "" {
		block = base.MustParseValue(configured)
	}
	_, err := conn.GetTracesByBlockNumber(block)
	return err, err == nil
}
