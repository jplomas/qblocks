// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package rpc

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/decode"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/logger"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/rpc/query"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/walk"
	"github.com/theQRL/go-qrl/crypto"
)

func qrlSelector(signature string) string {
	return "0x" + hex.EncodeToString(crypto.Keccak512([]byte(signature))[:4])
}

func qrlTokenAddressWord(address base.Address) string {
	return hex.EncodeToString(address.Bytes())
}

// GetTokenState returns token state for given block. `hexBlockNo` can be "latest" or "" for the latest
// block or decimal number or hex number with 0x prefix. (search: FromRpc)
func (conn *Connection) GetTokenState(tokenAddress base.Address, hexBlockNo string) (token *types.Token, err error) {
	if hexBlockNo == "" {
		hexBlockNo = "latest"
	} else if hexBlockNo != "latest" && !strings.HasPrefix(hexBlockNo, "0x") {
		hexBlockNo = fmt.Sprintf("0x%x", base.MustParseUint64(hexBlockNo))
	}
	payloads := []query.BatchPayload{
		{
			Key: "name", Optional: true,
			Payload: &query.Payload{
				Method: "eth_call",
				Params: query.Params{
					map[string]any{
						"to":   tokenAddress,
						"data": qrlSelector("name()"),
					},
					hexBlockNo,
				},
			},
		},
		{
			Key: "symbol", Optional: true,
			Payload: &query.Payload{
				Method: "eth_call",
				Params: query.Params{
					map[string]any{
						"to":   tokenAddress,
						"data": qrlSelector("symbol()"),
					},
					hexBlockNo,
				},
			},
		},
		{
			Key: "decimals", Optional: true,
			Payload: &query.Payload{
				Method: "eth_call",
				Params: query.Params{
					map[string]any{
						"to":   tokenAddress,
						"data": qrlSelector("decimals()"),
					},
					hexBlockNo,
				},
			},
		},
		{
			Key: "totalSupply", Optional: true,
			Payload: &query.Payload{
				Method: "eth_call",
				Params: query.Params{
					map[string]any{
						"to":   tokenAddress,
						"data": qrlSelector("totalSupply()"),
					},
					hexBlockNo,
				},
			},
		},
	}

	results, err := query.QueryBatch[string](conn.Chain, payloads)
	if err != nil {
		return
	}

	result := func(key string) string {
		if value := results[key]; value != nil {
			return *value
		}
		return ""
	}
	name, _ := decode.ArticulateStringOrBytes(result("name"))
	symbol, _ := decode.ArticulateStringOrBytes(result("symbol"))

	var decimals uint64 = 0
	strDecimals := result("decimals")
	parsedDecimals, parseErr := strconv.ParseUint(strDecimals, 0, 8)
	if parseErr == nil {
		decimals = uint64(parsedDecimals)
	}

	totalSupply := base.HexToWei(result("totalSupply"))

	// TODO: Maybe reconcsider this
	// TODO: According to ERC-20, name, symbol and decimals are optional, but such a token
	// TODO: would be of no use to us
	tokenType := types.TokenErc20
	// ERC-165 support is optional, so query it independently from token metadata.
	interfaceID := [4]byte{}
	for _, signature := range []string{
		"balanceOf(address)", "ownerOf(uint256)", "safeTransferFrom(address,address,uint256)",
		"safeTransferFrom(address,address,uint256,bytes)", "transferFrom(address,address,uint256)",
		"approve(address,uint256)", "setApprovalForAll(address,bool)", "getApproved(uint256)",
		"isApprovedForAll(address,address)",
	} {
		digest := crypto.Keccak512([]byte(signature))
		for i := range interfaceID {
			interfaceID[i] ^= digest[i]
		}
	}
	argument := [base.WideHexBytes]byte{}
	copy(argument[:], interfaceID[:])
	data := qrlSelector("supportsInterface(bytes4)") + hex.EncodeToString(argument[:])
	if response, err := query.Query[string](conn.Chain, "qrl_call", query.Params{map[string]any{"to": tokenAddress, "data": data}, hexBlockNo}); err == nil {
		if supported, err := decode.ArticulateBool(*response); err == nil && supported {
			tokenType = types.TokenErc721
		}
	}

	if tokenType == types.TokenErc20 && len(results) == 0 {
		return nil, errors.New(tokenAddress.Hex() + " address is not a token")
	}
	token = &types.Token{
		Address:     tokenAddress,
		Decimals:    decimals,
		Name:        name,
		Symbol:      symbol,
		TotalSupply: *totalSupply,
		TokenType:   tokenType,
	}

	return
}

// GetBalanceAtToken returns token balance for given block.
func (conn *Connection) GetBalanceAtToken(token, holder base.Address, bn base.Blknum) (*base.Wei, error) {
	if token.Equal(base.FAKE_ETH_ADDRESS) {
		return conn.getBalanceAt(holder, bn)
	}

	// Try reading from disk cache first
	tokenBalance := &types.Token{
		Holder:      holder,
		Address:     token,
		BlockNumber: bn,
	}
	if err := conn.ReadFromCache(tokenBalance); err == nil {
		return &tokenBalance.Balance, nil
	}

	hexBlockNo := fmt.Sprintf("0x%x", bn)
	if hexBlockNo != "" && hexBlockNo != "latest" && !strings.HasPrefix(hexBlockNo, "0x") {
		hexBlockNo = fmt.Sprintf("0x%x", base.MustParseUint64(hexBlockNo))
	}

	payloads := []query.BatchPayload{{
		Key: "balance",
		Payload: &query.Payload{
			Method: "eth_call",
			Params: query.Params{
				map[string]any{
					"to":   token.Hex(),
					"data": qrlSelector("balanceOf(address)") + qrlTokenAddressWord(holder),
				},
				hexBlockNo,
			},
		},
	}}

	output, err := query.QueryBatch[string](conn.Chain, payloads)
	if err != nil {
		return nil, err
	}

	var balance *base.Wei
	if output["balance"] == nil {
		balance = base.NewWei(0)
	} else {
		balance = base.HexToWei(*output["balance"])
	}

	// Write to disk cache
	tokenBalance.Balance = *balance
	tokenBalance.Timestamp = conn.GetBlockTimestamp(bn)
	if err := conn.WriteToCache(tokenBalance, walk.Cache_Tokens, tokenBalance.Timestamp); err != nil {
		logger.Warn("Failed to write token balance to cache:", err)
	}

	return balance, nil
}

// GetAllowanceAtToken returns token allowance for given block.
func (conn *Connection) GetAllowanceAtToken(token, owner, spender base.Address, bn base.Blknum) (*base.Wei, error) {
	if token.IsZero() {
		return base.NewWei(0), fmt.Errorf("token address cannot be zero")
	}
	if owner.IsZero() {
		return base.NewWei(0), fmt.Errorf("owner address cannot be zero")
	}
	if spender.IsZero() {
		return base.NewWei(0), fmt.Errorf("spender address cannot be zero")
	}

	approval := &types.Approval{
		Owner:       owner,
		Token:       token,
		Spender:     spender,
		BlockNumber: bn,
	}
	if err := conn.ReadFromCache(approval); err == nil {
		return &approval.Allowance, nil
	}

	data := qrlSelector("allowance(address,address)") + qrlTokenAddressWord(owner) + qrlTokenAddressWord(spender)

	var blockParam string
	if bn == 0 {
		blockParam = "latest"
	} else {
		blockParam = fmt.Sprintf("0x%x", bn)
	}

	payloads := []query.BatchPayload{{
		Key: "allowance",
		Payload: &query.Payload{
			Method: "eth_call",
			Params: query.Params{
				map[string]any{
					"to":   token.Hex(),
					"data": data,
				},
				blockParam,
			},
		},
	}}

	output, err := query.QueryBatch[string](conn.Chain, payloads)
	if err != nil {
		return base.NewWei(0), fmt.Errorf("failed to query token allowance: %w", err)
	}

	var allowance *base.Wei
	if output["allowance"] == nil {
		allowance = base.NewWei(0)
	} else {
		allowance = base.HexToWei(*output["allowance"])
		if allowance == nil {
			return base.NewWei(0), fmt.Errorf("failed to parse allowance response")
		}
	}

	// Write to disk cache
	approval.Allowance = *allowance
	approval.Timestamp = conn.GetBlockTimestamp(bn)
	if err := conn.WriteToCache(approval, walk.Cache_Approvals, approval.Timestamp); err != nil {
		logger.Warn("Failed to write approval to cache:", err)
	}

	return allowance, nil
}
