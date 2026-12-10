// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package index

import (
	"bytes"
	"encoding/binary"
	"io"
	"sort"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

const (
	// AddrRecordWidth - size of Address Record
	AddrRecordWidth = 28
)

// ReadAddressRecord reads the next address table entry.
func (chunk *Index) ReadAddressRecord() (types.AddrRecord, error) {
	var record types.AddrRecord
	address := make([]byte, chunk.addressBytes)
	if _, err := io.ReadFull(chunk.File, address); err != nil {
		return record, err
	}
	var location [2]uint32
	if err := binary.Read(chunk.File, binary.LittleEndian, &location); err != nil {
		return record, err
	}
	record.Address = base.BytesToAddress(address)
	record.Offset, record.Count = location[0], location[1]
	return record, nil
}

func (chunk *Index) readAddressRecordAt(pos int) (types.AddrRecord, error) {
	offset := int64(HeaderWidth) + int64(pos)*int64(chunk.addressBytes+8)
	if _, err := chunk.File.Seek(offset, io.SeekStart); err != nil {
		return types.AddrRecord{}, err
	}
	return chunk.ReadAddressRecord()
}

func (chunk *Index) searchForAddressRecord(address base.Address) (int, error) {
	if len(address.Bytes()) != chunk.addressBytes {
		return -1, nil
	}
	var searchErr error
	pos := sort.Search(int(chunk.Header.AddressCount), func(pos int) bool {
		if searchErr != nil {
			return true
		}
		var record types.AddrRecord
		record, searchErr = chunk.readAddressRecordAt(pos)
		return searchErr != nil || bytes.Compare(record.Address.Bytes(), address.Bytes()) >= 0
	})
	if searchErr != nil || pos == int(chunk.Header.AddressCount) {
		return -1, searchErr
	}
	record, err := chunk.readAddressRecordAt(pos)
	if err != nil || !record.Address.Equal(address) {
		return -1, err
	}
	return pos, nil
}
