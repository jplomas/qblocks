// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package base

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/theQRL/go-qrl/common"
)

// Hash is a wrapper for go-ethereum's Hash type that always
// return lower case hex.
type Hash struct {
	common.Hash `json:"hash"`
	wide        string
}

// Hex returns string representation of an hash. Unlike addresses, we do not shorten zero hashes.
func (h *Hash) Hex() string {
	if h.wide != "" {
		return "0x" + hex.EncodeToString([]byte(h.wide))
	}
	// if h.IsZero() {
	// 	return "0x0"
	// }
	return bytesToHashString(h.Hash.Bytes())
}

func (h *Hash) String() string {
	return h.Hex()
}

// Format is used by Stringer don't remove
func (h Hash) Format(s fmt.State, c rune) {
	_ = c
	_, _ = s.Write([]byte(h.Hex()))
}

// MarshalText is used by Stringer don't remove
func (h Hash) MarshalText() ([]byte, error) {
	return []byte(h.Hex()), nil
}

func (h *Hash) UnmarshalJSON(data []byte) error {
	if string(data) == "\"0x0\"" || string(data) == "\"\"" || string(data) == "null" {
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err == nil {
		if raw, ok := decodeWideHex(value, "0x"); ok {
			h.SetBytes(raw)
			return nil
		}
	}
	h.wide = ""
	return h.Hash.UnmarshalJSON(data)
}

// SetHex sets the hash based on the provided string
func (h *Hash) SetHex(value string) {
	if raw, ok := decodeWideHex(value, "0x"); ok {
		h.SetBytes(raw)
		return
	}
	h.wide = ""
	h.Hash = common.HexToHash(value)
}

func (h *Hash) SetBytes(value []byte) {
	if len(value) == WideHexBytes {
		*h = Hash{wide: string(value)}
		return
	}
	h.wide = ""
	h.Hash.SetBytes(value)
}

func (h Hash) Bytes() []byte {
	if h.wide != "" {
		return []byte(h.wide)
	}
	return h.Hash.Bytes()
}

func (h Hash) MarshalCache(writer io.Writer) error {
	return writeCacheBytes(writer, h.Bytes())
}

// IsZero returns true if an hash is a zero value or 0x0.
func (h *Hash) IsZero() bool {
	if h.wide != "" {
		return h.wide == string(make([]byte, WideHexBytes))
	}
	v := bytesToHashString(h.Hash.Bytes())
	return v == "0x0000000000000000000000000000000000000000000000000000000000000000"
}

func (h *Hash) UnmarshalCache(_ uint64, reader io.Reader) error {
	value, err := readCacheBytes(reader, 32)
	if err == nil {
		h.SetBytes(value)
	}
	return err
}

func (h *Hash) Common() common.Hash {
	return common.BytesToHash(h.Bytes())
}

func (h *Hash) SetCommon(c *common.Hash) Hash {
	return BytesToHash(c.Bytes())
}

// HexToHash returns new hash with the given string
// as value.
func HexToHash(hex string) (hash Hash) {
	hash.SetHex(hex)
	return
}

func BytesToHash(b []byte) (hash Hash) {
	hash.SetBytes(b)
	return
}

func bytesToHashString(hashBytes []byte) string {
	return "0x" + hex.EncodeToString(hashBytes)
}

func IsValidHex(typ string, val string, nBytes int) (bool, error) {
	if _, err := ValidHex(val, nBytes); err != nil {
		if errors.Is(err, ErrInvalidLength) {
			return false, fmt.Errorf("the %s option (%s) must be %d bytes long", typ, val, nBytes)
		} else if errors.Is(err, ErrInvalidHex) {
			return false, fmt.Errorf("the %s option (%s) must be hex", typ, val)
		} else if errors.Is(err, ErrNoLeading0x) {
			return false, fmt.Errorf("the %s option (%s) must start with '0x'", typ, val)
		}
		return false, err
	}
	return true, nil
}
