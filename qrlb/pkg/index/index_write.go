// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package index

import (
	"encoding/binary"
	"github.com/theQRL/go-qrl/common"
	"io"
	"os"
	"unsafe"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/config"
)

// updateTag updates both the index and the bloom filter headers for a chunk.
// This is a non-recoverable operation. The caller must take care of making a backup of
// the file before we start if desired.
func (idx *Index) updateTag(tag, fileName string) error {
	var err error
	if idx.File, err = os.OpenFile(fileName, os.O_RDWR, 0644); err != nil {
		return err

	} else {
		defer func() {
			_ = idx.File.Sync() // probably redundant
			_ = idx.File.Close()
			idx.File = nil
		}()

		// don't love this, but it saves us from having to read in and preserve the header
		_, _ = idx.File.Seek(int64(unsafe.Sizeof(idx.Header.Magic)), io.SeekStart)
		if err = binary.Write(idx.File, binary.LittleEndian, common.BytesToHash(config.HeaderHash(tag))); err != nil {
			return err
		}
	}

	return nil
}
