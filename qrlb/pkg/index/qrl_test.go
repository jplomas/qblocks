// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package index

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

func TestQRLIndexAddressLookup(t *testing.T) {
	first := base.HexToAddress("Q01" + strings.Repeat("ab", 63))
	second := base.HexToAddress("Q02" + strings.Repeat("ab", 63))
	path := filepath.Join(t.TempDir(), "000000001-000000002.bin")
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := binary.Write(out, binary.LittleEndian, indexHeader{Magic: qrlIndexMagic, AddressCount: 2, AppearanceCount: 2}); err != nil {
		t.Fatal(err)
	}
	for i, addr := range []base.Address{first, second} {
		if _, err := out.Write(addr.Bytes()); err != nil {
			t.Fatal(err)
		}
		if err := binary.Write(out, binary.LittleEndian, [2]uint32{uint32(i), 1}); err != nil {
			t.Fatal(err)
		}
	}
	if err := binary.Write(out, binary.LittleEndian, []types.AppRecord{{BlockNumber: 1}, {BlockNumber: 2}}); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	idx, err := OpenIndex(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	for i, addr := range []base.Address{first, second} {
		got := idx.ReadAppearances(addr)
		if got.Err != nil || got.AppRecords == nil || len(*got.AppRecords) != 1 || (*got.AppRecords)[0].BlockNumber != uint32(i+1) {
			t.Fatalf("incorrect appearance for %s: %+v", addr, got)
		}
	}
}
