// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package articulate

import (
	"strings"
	"testing"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/abi"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/topics"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
)

func TestQRLTransferLog(t *testing.T) {
	from := strings.Repeat("ab", base.WideHexBytes)
	to := strings.Repeat("cd", base.WideHexBytes)
	log := &types.Log{
		Topics: []base.Hash{
			topics.QRLTransferTopic,
			base.HexToHash("0x" + from),
			base.HexToHash("0x" + to),
		},
		Data: "0x" + strings.Repeat("00", base.WideHexBytes-1) + "2a",
	}
	articulated, err := articulateLogFromMap(log, &abi.SelectorSyncMap{})
	if err != nil {
		t.Fatal(err)
	}
	if articulated == nil || articulated.Name != "Transfer" || len(articulated.Inputs) != 3 {
		t.Fatalf("unexpected decoded event: %+v", articulated)
	}
	for i, expected := range []string{"Q" + from, "Q" + to, "42"} {
		if actual := articulated.Inputs[i].Value; actual != expected {
			t.Fatalf("argument %d: got %v, want %s", i, actual, expected)
		}
	}
}
