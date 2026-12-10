// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package monitor

import (
	"strings"
	"testing"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

func TestGetAppearancesQRLAddress(t *testing.T) {
	address := "Q" + strings.Repeat("42", 64)
	lines := []string{
		address + "\t000000001\t00003",
		address + "\t000000002\t00000",
		address + "\t000000003\t00009",
	}
	got := getAppearances(address, lines, 1, 0)
	if got == nil || len(*got) != 2 ||
		(*got)[0] != (types.AppRecord{BlockNumber: 2, TransactionIndex: 0}) ||
		(*got)[1] != (types.AppRecord{BlockNumber: 3, TransactionIndex: 9}) {
		t.Fatalf("unexpected appearances: %v", got)
	}
}
