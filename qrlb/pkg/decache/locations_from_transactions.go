// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package decache

import (
	"errors"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/cache"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/identifiers"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/rpc"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
	"github.com/theQRL/go-qrl"
)

func LocationsFromTransactions(conn *rpc.Connection, ids []identifiers.Identifier) ([]cache.Locator, error) {
	locations := make([]cache.Locator, 0)
	for _, rng := range ids {
		txIds, err := rng.ResolveTxs(conn.Chain)
		if err != nil && !errors.Is(err, qrl.NotFound) {
			continue
		}
		for _, app := range txIds {
			// walk.Cache_Transactions
			tx := &types.Transaction{
				BlockNumber:      base.Blknum(app.BlockNumber),
				TransactionIndex: base.Txnum(app.TransactionIndex),
			}
			locations = append(locations, tx)

			// walk.Cache_Traces
			locations = append(locations, &types.TraceGroup{
				BlockNumber:      tx.BlockNumber,
				TransactionIndex: tx.TransactionIndex,
			})
		}
	}
	return locations, nil
}
