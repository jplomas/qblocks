// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package base

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestQRLWireValues(t *testing.T) {
	addressText := "Q" + strings.Repeat("ab", 64)
	hashText := "0x" + strings.Repeat("cd", 64)
	var result struct {
		Address Address
		Hash    Hash
	}
	data := []byte(`{"Address":"` + strings.ToLower(addressText) + `","Hash":"` + hashText + `"}`)
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Address.Hex() != addressText || result.Hash.Hex() != hashText {
		t.Fatalf("lost QRL wire bytes: %s %s", result.Address.Hex(), result.Hash.Hex())
	}
	if result.Address != HexToAddress(addressText) || result.Hash != HexToHash(hashText) {
		t.Fatal("JSON and hex constructors disagree")
	}
	var cache bytes.Buffer
	if err := WriteValue(&cache, result.Address); err != nil {
		t.Fatal(err)
	}
	if err := WriteValue(&cache, result.Hash); err != nil {
		t.Fatal(err)
	}
	var addr Address
	var hash Hash
	if err := ReadValue(&cache, &addr, 0); err != nil {
		t.Fatal(err)
	}
	if err := ReadValue(&cache, &hash, 0); err != nil {
		t.Fatal(err)
	}
	if addr != result.Address || hash != result.Hash {
		t.Fatal("cache round trip changed QRL wire values")
	}
}
