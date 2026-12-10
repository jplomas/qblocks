// Copyright 2021 The TrueBlocks Authors. All rights reserved.
// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.
// Use of this source code is governed by a license that can
// be found in the LICENSE file.

package abi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/logger"
	"github.com/theQRL/go-qrl/accounts/abi"
	"github.com/theQRL/go-qrl/common"
)

func Test_Abi_Decode(t *testing.T) {
	const definition = `[{"constant":true,"inputs":[{"name":"","type":"address"}],"name":"isBar","outputs":[{"name":"","type":"bool"}],"type":"function"}]`

	abi, err := abi.JSON(strings.NewReader(definition))
	if err != nil {
		logger.Panic(err)
	}
	out, err := abi.Pack("isBar", common.BytesToAddress([]byte{1}))
	if err != nil {
		t.Error(err)
	}
	fmt.Printf("%x\n", out)

	i, _ := abi.Unpack("isBar", out[4:])
	fmt.Printf("%v\n", i)
}
