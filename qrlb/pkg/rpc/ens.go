// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package rpc

import (
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/utils"
)

// GetEnsAddresses normalizes address inputs for existing callers.
func (conn *Connection) GetEnsAddresses(addrs []string) ([]string, bool) {
	out := make([]string, 0, len(addrs))
	for _, addr := range addrs {
		canonical, _ := conn.GetEnsAddress(addr)
		out = append(out, canonical)
	}
	return out, false
}

func (conn *Connection) GetEnsAddress(addr string) (string, bool) {
	if len(addr) == 1+2*base.WideHexBytes && base.IsValidAddress(addr) {
		return base.HexToAddress(addr).String(), false
	}
	return utils.LowerIfHex(addr), false
}

func (conn *Connection) GetEnsName(addr string) (string, bool) {
	return conn.GetEnsAddress(addr)
}

func IsSame(a, b string) bool {
	return strings.EqualFold(a, b)
}
