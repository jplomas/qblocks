// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package base

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/theQRL/go-qrl/common"
	"golang.org/x/crypto/sha3"
)

// Address preserves the full QRL address and supports narrow legacy identifiers.
type Address struct {
	short [20]byte
	wide  string
}

// A few well-known address. ZeroAddr, of course, is 0x0. NotAMonitor is a marker to signify the end
// of the monitor list produced by ListMonitors. SentinelAddr is for misconfigured miner appearances
var (
	NotAMonitor  = HexToAddress("0x1234deaddeaddead98766789deaddeaddead4321")
	SentinelAddr = HexToAddress("0xdeaddeaddeaddeaddeaddeaddeaddeaddeaddead")
	ZeroAddr     = HexToAddress("0x0")
)

// Hex returns string representation of an address
func (a *Address) Hex() string {
	if a.wide != "" {
		return "Q" + hex.EncodeToString([]byte(a.wide))
	}
	if a.IsZero() {
		return "0x0"
	}
	return bytesToAddressString(a.short[:])
}

// CacheKey keeps compound cache filenames within filesystem filename limits.
func (a Address) CacheKey() string {
	if a.wide != "" {
		hash := sha256.Sum256(a.Bytes())
		return hex.EncodeToString(hash[:])
	}
	return hex.EncodeToString(a.Bytes())
}

func (a *Address) DefaultSymbol() string {
	return a.Hex()[:min(len(a.Hex()), 6)]
}

func (a Address) String() string {
	return a.Hex()
}

// Format is used by Stringer don't remove
func (a Address) Format(s fmt.State, c rune) {
	_ = c
	_, _ = s.Write([]byte(a.Hex()))
}

// MarshalText is used by Stringer don't remove
func (a Address) MarshalText() ([]byte, error) {
	return []byte(a.Hex()), nil
}

// SetHex sets the address based on the provided string
func (a *Address) SetHex(value string) {
	if raw, ok := decodeWideHex(value, "Q"); ok {
		a.SetBytes(raw)
		return
	}
	if raw, ok := decodeWideHex(value, "0x"); ok {
		a.SetBytes(raw)
		return
	}
	a.SetBytes(common.FromHex(value))
}

func (a *Address) SetBytes(value []byte) {
	if len(value) == WideHexBytes {
		*a = Address{wide: string(value)}
		return
	}
	*a = Address{}
	if len(value) > len(a.short) {
		value = value[len(value)-len(a.short):]
	}
	copy(a.short[len(a.short)-len(value):], value)
}

func (a Address) Bytes() []byte {
	if a.wide != "" {
		return []byte(a.wide)
	}
	return a.short[:]
}

func (a *Address) UnmarshalCache(_ uint64, reader io.Reader) error {
	value, err := readCacheBytes(reader, 20)
	if err == nil {
		a.SetBytes(value)
	}
	return err
}

func (a Address) MarshalCache(writer io.Writer) error {
	return writeCacheBytes(writer, a.Bytes())
}

// IsZero returns true if an address is a zero value or 0x0.
func (a *Address) IsZero() bool {
	if a.wide != "" {
		return a.wide == string(make([]byte, WideHexBytes))
	}
	return a.short == [20]byte{}
}

// UnmarshalJSON decodes a QRL address or a legacy narrow identifier.
func (a *Address) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value == "" || value == "0x0" {
		*a = ZeroAddr
		return nil
	}
	if raw, ok := decodeWideHex(value, "Q"); ok {
		a.SetBytes(raw)
		return nil
	}
	if ok, err := ValidHex(value, len(a.short)); !ok {
		return fmt.Errorf("invalid address %q: %w", value, err)
	}
	a.SetHex(value)
	return nil
}

func (a *Address) UnmarshalCSV(hex string) error {
	*a = HexToAddress(hex)
	return nil
}

func (a *Address) Common() common.Address {
	return common.BytesToAddress(a.Bytes())
}

func (a *Address) SetCommon(c *common.Address) Address {
	return BytesToAddress(c.Bytes())
}

// HexToAddress returns new address with the given string as value.
func HexToAddress(hex string) (addr Address) {
	addr.SetHex(hex)
	return
}

func BytesToAddress(b []byte) (addr Address) {
	addr.SetBytes(b)
	return
}

func bytesToAddressString(addressBytes []byte) string {
	return "0x" + hex.EncodeToString(addressBytes)
}

func (a *Address) Pad32() string {
	return "000000000000000000000000" + a.Hex()[2:]
}

func (a *Address) Equal(b Address) bool {
	return bytes.Equal(a.Bytes(), b.Bytes())
}

func (a *Address) NotEqual(b Address) bool {
	return !a.Equal(b)
}

func (a *Address) LessThan(b Address) bool {
	return bytes.Compare(a.Bytes(), b.Bytes()) < 0
}

func (a *Address) LessThanOrEqual(b Address) bool {
	return a.LessThan(b) || a.Equal(b)
}

func (a *Address) GreaterThan(b Address) bool {
	return !a.LessThanOrEqual(b)
}

func (a *Address) GreaterThanOrEqual(b Address) bool {
	return !a.LessThan(b)
}

// As per EIP 1352, all addresses less or equal to the following value are reserved for pre-compiles.
// We don't index precompiles. https://eips.ethereum.org/EIPS/eip-1352
var maxPrecompileAddr = HexToAddress("0x000000000000000000000000000000000000ffff")

// IsPrecompile Returns true if the address is not a precompile (and not the zero address by extension)
func (a *Address) IsPrecompile() bool {
	if a.wide != "" {
		return bytes.Compare(a.Bytes(), append(make([]byte, WideHexBytes-20), maxPrecompileAddr.Bytes()...)) <= 0
	}
	return a.LessThanOrEqual(maxPrecompileAddr)
}

// AddressFromPath returns an address from a path -- is assumes the filename is
// a valid address starting with 0x and ends with the fileType. if the path does
// not contain an address, an error is returned. If the path does not end with the
// given fileType, it panics.
func AddressFromPath(path, fileType string) (Address, error) {
	_, fileName := filepath.Split(path)

	if !strings.HasSuffix(fileName, fileType) {
		return ZeroAddr, fmt.Errorf("file name %q does not have the expected file type suffix %q", fileName, fileType)
	}

	if !strings.HasPrefix(fileType, ".") {
		return ZeroAddr, fmt.Errorf("file type %q should have a leading dot", fileType)
	}

	// Check that the fileName is long enough to contain a valid address and the fileType.
	// A valid address is 42 characters (including "0x"). We require a '.' to separate the address from the file type.
	if len(fileName) < (42+len(fileType)) || !(strings.HasPrefix(fileName, "0x") || strings.HasPrefix(fileName, "Q")) || !strings.Contains(fileName, ".") {
		return ZeroAddr, fmt.Errorf("path %q does not appear to contain a valid address", path)
	}

	parts := strings.Split(fileName, ".")
	return HexToAddress(parts[0]), nil
}

func IsHex(str string) bool {
	return len(strings.Trim(str[2:], "0123456789abcdefABCDEF")) == 0
}

var ErrNoLeading0x = errors.New("hex string must start with 0x")
var ErrInvalidLength = errors.New("hex string must be an even length")
var ErrInvalidHex = errors.New("hex string must contain only hex characters")

func ValidHex(val string, nBytes int) (bool, error) {
	return isValidHex(val, nBytes)
}

func isValidHex(val string, nBytes int) (bool, error) {
	if !strings.HasPrefix(val, "0x") {
		return false, ErrNoLeading0x
	} else if len(val) != (2 + nBytes*2) {
		return false, ErrInvalidLength
	} else if !IsHex(val) {
		return false, ErrInvalidHex
	}
	return true, nil
}

func IsValidAddress(val string) bool {
	ok, _ := IsValidAddressE(val)
	return ok
}

func IsValidAddressE(val string) (bool, error) {
	if strings.HasSuffix(val, ".eth") {
		if strings.ContainsAny(val, " \t\n\r") {
			return false, nil
		}
		return true, nil
	}
	if _, ok := decodeWideHex(val, "Q"); ok {
		return true, nil
	}
	return isValidHex(val, 20)
}

var (
	// FAKE_ETH_ADDRESS is the address we use to represent ETH in the ledgers
	FAKE_ETH_ADDRESS = HexToAddress("0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee")
	// EndOfBlockSentinel is used in some streaming instances to make the end of a block
	EndOfBlockSentinel = HexToAddress("0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef")
	// EndOfStreamSentinel is used in some streaming instances to make the end of the stream
	EndOfStreamSentinel = HexToAddress("0xbeefdeadbeefdeadbeefdeadbeefdeadbeefdead")
)

// GetTestPublisher does not get customized per chain. We can only test against mainnet currently
func GetTestPublisher() Address {
	return HexToAddress("0xf503017d7baf7fbc0fff7492b751025c6a78179b")
}

// CheckSum returns the checksum address of the given address. We might want this, for example,
// to pick up ABIs and source code from Sourcify which requires checksum addresses.
func (a *Address) CheckSum() string {
	prefix := "0x"
	text := []byte(a.Hex()[2:])
	var checksum []byte
	if a.wide != "" {
		prefix = "Q"
		text = []byte(a.Hex()[1:])
		checksum = make([]byte, WideHexBytes)
		hash := sha3.NewShake256()
		_, _ = hash.Write(text)
		_, _ = hash.Read(checksum)
	} else {
		hash := sha3.NewLegacyKeccak256()
		_, _ = hash.Write(text)
		checksum = hash.Sum(nil)
	}
	nibbles := hex.EncodeToString(checksum)
	for i, char := range text {
		if char >= 'a' && char <= 'f' && nibbles[i] >= '8' {
			text[i] = char - ('a' - 'A')
		}
	}
	return prefix + string(text)
}

// Display returns a string representation of the address with the left and right most characters
// displayed. If left is 0, only the `right` trailing characters are display. If right is 0,
// only the `left` leading characters are displayed. Otherwise, all the characters between left
// and right are replaced with three dots.
func (a *Address) Display(left, right int) string {
	prefix := "0x"
	if a.wide != "" {
		prefix = "Q"
	}
	ret := a.Hex()[len(prefix):]
	n := len(ret)
	if (left == 0 && right == 0) || left > n || right > n || (left+right) > n {
		return prefix + ret
	} else if left == 0 {
		return prefix + ret[len(ret)-right:]
	} else if right == 0 {
		return prefix + ret[:left]
	} else {
		return prefix + ret[:left] + "..." + ret[len(ret)-right:]
	}
}

const WideHexBytes = 64

func decodeWideHex(value, prefix string) ([]byte, bool) {
	raw, found := strings.CutPrefix(value, prefix)
	if !found && prefix == "Q" {
		raw, found = strings.CutPrefix(value, "q")
	}
	if !found || len(raw) != 2*WideHexBytes {
		return nil, false
	}
	decoded, err := hex.DecodeString(raw)
	return decoded, err == nil
}
