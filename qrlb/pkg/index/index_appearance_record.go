// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package index

import (
	"encoding/binary"
	"io"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

const (
	// AppRecordWidth - size of Appearance Record
	AppRecordWidth = 8
)

func (chunk *Index) ReadAppearancesAndReset(addrRecord *types.AddrRecord) (apps []types.AppRecord, err error) {
	offset, err := chunk.File.Seek(0, io.SeekCurrent)
	if err != nil {
		return apps, err
	}

	apps, err = chunk.readAppearanceRecords(addrRecord)
	if err != nil {
		return apps, err
	}

	_, err = chunk.File.Seek(offset, io.SeekStart)
	if err != nil {
		return apps, err
	}

	return apps, nil
}

func (chunk *Index) readAppearanceRecords(addrRecord *types.AddrRecord) (apps []types.AppRecord, err error) {
	readLocation := chunk.AppTableStart + int64(AppRecordWidth)*int64(addrRecord.Offset)

	_, err = chunk.File.Seek(readLocation, io.SeekStart)
	if err != nil {
		return
	}

	apps = make([]types.AppRecord, addrRecord.Count)
	err = binary.Read(chunk.File, binary.LittleEndian, &apps)

	return
}
