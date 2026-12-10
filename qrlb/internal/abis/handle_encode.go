// Copyright 2021 The TrueBlocks Authors. All rights reserved.
// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.
// Use of this source code is governed by a license that can
// be found in the LICENSE file.

package abisPkg

import (
	"fmt"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/abi"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/output"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/crypto"
)

func (opts *AbisOptions) HandleEncode(rCtx *output.RenderCtx) error {
	fetchData := func(modelChan chan types.Modeler, errorChan chan error) {
		funcs := abi.ExtractSigs(opts.Encode)
		if len(funcs) == 0 {
			errorChan <- fmt.Errorf("not a valid function signature in HandleEncode: %s", opts.Encode)
			return
		}
		for _, f := range funcs {
			enc := hexutil.Encode(crypto.Keccak512([]byte(f.Signature)))
			if f.FunctionType == "function" {
				enc = enc[:10]
			}
			f.Encoding = enc
			modelChan <- &f
		}
	}
	return output.StreamMany(rCtx, fetchData, opts.Globals.OutputOpts())
}
