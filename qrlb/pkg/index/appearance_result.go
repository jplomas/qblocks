// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package index

import (
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/ranges"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

// AppearanceResult carries the appearances found in a single Index for the given address.
type AppearanceResult struct {
	Address    base.Address
	Range      ranges.FileRange
	AppRecords *[]types.AppRecord
	Err        error
}

// ReadAppearances searches an already-opened Index for the given address. Returns a AppearanceResult or nil
func (chunk *Index) ReadAppearances(address base.Address) *AppearanceResult {
	ret := AppearanceResult{Address: address, Range: chunk.Range}

	foundAt, err := chunk.searchForAddressRecord(address)
	ret.Err = err
	if foundAt == -1 {
		return &ret
	}

	addressRecord, err := chunk.readAddressRecordAt(foundAt)
	if err != nil {
		ret.Err = err
		return &ret
	}

	appearances, err := chunk.readAppearanceRecords(&addressRecord)
	if err != nil {
		ret.Err = err
		return &ret
	}

	ret.AppRecords = &appearances
	return &ret
}
