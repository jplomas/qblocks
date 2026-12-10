// Copyright 2016, 2024 The TrueBlocks Authors. All rights reserved.
// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.
// Use of this source code is governed by a license that can
// be found in the LICENSE file.
/*
 * Parts of this file were auto generated. Edit only those parts of
 * the code inside of 'EXISTING_CODE' tags.
 */

package types

// EXISTING_CODE
import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"reflect"
	"strings"

	"github.com/theQRL/go-qrl/accounts/abi"
	"github.com/theQRL/go-qrl/common"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
)

// EXISTING_CODE

type Parameter struct {
	Components    []Parameter     `json:"components,omitempty"`
	Indexed       bool            `json:"indexed,omitempty"`
	InternalType  string          `json:"internalType,omitempty"`
	Name          string          `json:"name"`
	StrDefault    string          `json:"strDefault,omitempty"`
	ParameterType string          `json:"type"`
	Value         any             `json:"value,omitempty"`
	Calcs         *ParameterCalcs `json:"calcs,omitempty"`
	// EXISTING_CODE
	// EXISTING_CODE
}

func (s Parameter) String() string {
	bytes, _ := json.Marshal(s)
	return string(bytes)
}

func (s *Parameter) Model(chain, format string, verbose bool, extraOpts map[string]any) Model {
	var order []string

	props := NewModelProps(chain, format, verbose, extraOpts)

	rawNames := []Labeler{}
	model := s.RawMap(props, &rawNames)
	for k, v := range s.CalcMap(props) {
		model[k] = v
	}

	// EXISTING_CODE
	order = []string{
		"type",
		"name",
	}

	if format == "json" {
		if s.Indexed {
			order = append(order, "indexed")
		}
		if s.ParameterType != s.InternalType {
			order = append(order, "internalType")
		}
		if len(s.Components) > 0 {
			order = append(order, "components")
		}
	}
	// EXISTING_CODE

	for _, item := range rawNames {
		key := item.name + "Name"
		if _, exists := model[key]; exists {
			order = append(order, key)
		}
	}
	order = reorderFields(order)

	return Model{
		Data:  model,
		Order: order,
	}
}

// RawMap returns a map containing only the raw/base fields for this Parameter.
func (s *Parameter) RawMap(p *ModelProps, needed *[]Labeler) map[string]any {
	model := map[string]any{
		// EXISTING_CODE
		"name": s.Name,
		"type": s.ParameterType,
		// EXISTING_CODE
	}

	// EXISTING_CODE
	// EXISTING_CODE

	return labelAddresses(p, model, needed)
}

// CalcMap returns a map containing the calculated/derived fields for this type.
func (s *Parameter) CalcMap(p *ModelProps) map[string]any {
	_ = p // delint
	model := map[string]any{
		// EXISTING_CODE
		// EXISTING_CODE
	}

	// EXISTING_CODE
	if p.Format == "json" {
		if s.Indexed {
			model["indexed"] = s.Indexed
		}
		if s.ParameterType != s.InternalType {
			model["internalType"] = s.InternalType
		}
		if len(s.Components) > 0 {
			model["components"] = s.Components
		}
	}
	// EXISTING_CODE

	return model
}

func (s *Parameter) MarshalCache(writer io.Writer) (err error) {
	// Components
	components := make([]base.Marshaler, 0, len(s.Components))
	for _, component := range s.Components {
		components = append(components, &component)
	}
	if err = base.WriteValue(writer, components); err != nil {
		return err
	}

	// Indexed
	if err = base.WriteValue(writer, s.Indexed); err != nil {
		return err
	}

	// InternalType
	if err = base.WriteValue(writer, s.InternalType); err != nil {
		return err
	}

	// Name
	if err = base.WriteValue(writer, s.Name); err != nil {
		return err
	}

	// StrDefault
	if err = base.WriteValue(writer, s.StrDefault); err != nil {
		return err
	}

	// ParameterType
	if err = base.WriteValue(writer, s.ParameterType); err != nil {
		return err
	}

	// Value
	value, err := json.Marshal(s.Value)
	if err != nil {
		return fmt.Errorf("cannot marshal Value: %w", err)
	}
	if err = base.WriteValue(writer, value); err != nil {
		return err
	}

	return nil
}

func (s *Parameter) UnmarshalCache(fileVersion uint64, reader io.Reader) (err error) {
	// Check for compatibility and return cache.ErrIncompatibleVersion to invalidate this item (see #3638)
	// EXISTING_CODE
	// EXISTING_CODE

	// Components
	s.Components = make([]Parameter, 0)
	if err = base.ReadValue(reader, &s.Components, fileVersion); err != nil {
		return err
	}

	// Indexed
	if err = base.ReadValue(reader, &s.Indexed, fileVersion); err != nil {
		return err
	}

	// InternalType
	if err = base.ReadValue(reader, &s.InternalType, fileVersion); err != nil {
		return err
	}

	// Name
	if err = base.ReadValue(reader, &s.Name, fileVersion); err != nil {
		return err
	}

	// StrDefault
	if err = base.ReadValue(reader, &s.StrDefault, fileVersion); err != nil {
		return err
	}

	// ParameterType
	if err = base.ReadValue(reader, &s.ParameterType, fileVersion); err != nil {
		return err
	}

	// Value
	var value string
	if err = base.ReadValue(reader, &value, fileVersion); err != nil {
		return err
	}
	if err = json.Unmarshal([]byte(value), &s.Value); err != nil {
		return fmt.Errorf("cannot unmarshal Value: %w", err)
	}

	s.FinishUnmarshal(fileVersion)

	return nil
}

// FinishUnmarshal is used by the cache. It may be unused depending on auto-code-gen
func (s *Parameter) FinishUnmarshal(fileVersion uint64) {
	_ = fileVersion
	s.Calcs = nil
	// EXISTING_CODE
	// EXISTING_CODE
}

// ParameterCalcs holds lazy-loaded calculated fields for Parameter
type ParameterCalcs struct {
	// EXISTING_CODE
	Indexed      bool   `json:"indexed,omitempty"`
	InternalType string `json:"internalType,omitempty"`
	// EXISTING_CODE
}

func (s *Parameter) EnsureCalcs(p *ModelProps, fieldFilter []string) error {
	_ = fieldFilter // delint
	if s.Calcs != nil {
		return nil
	}

	calcMap := s.CalcMap(p)
	if len(calcMap) == 0 {
		return nil
	}

	jsonBytes, err := json.Marshal(calcMap)
	if err != nil {
		return err
	}

	s.Calcs = &ParameterCalcs{}
	return json.Unmarshal(jsonBytes, s.Calcs)
}

// EXISTING_CODE
//

// DisplayName returns parameter name if defined, or a default name "val_" + index
func (s *Parameter) DisplayName(index int) string {
	if s.Name != "" {
		return s.Name
	}
	return "val_" + fmt.Sprint(index)
}

func parametersToMap(params []Parameter) (result map[string]any) {
	// This produces `null` in JSON instead of an empty object (`{}`)
	if len(params) == 0 {
		return nil
	}
	result = make(map[string]any)
	for index, param := range params {
		if param.Value == "0x" || param.Value == "0x0" {
			continue
		}
		result[param.DisplayName(index)] = param.Value
	}
	return
}

// AbiType converts the Parameter's Value to the proper Go type for ABI encoding.
// The Value field is expected to be a string (as it comes from Wails or other sources).
func (p *Parameter) AbiType(abiType *abi.Type) (any, error) {
	// Convert Value to string
	var valueStr string
	switch v := p.Value.(type) {
	case string:
		valueStr = v
	case nil:
		return nil, errors.New("parameter value is nil")
	default:
		valueStr = fmt.Sprintf("%v", v)
	}

	if valueStr == "" && abiType.T != abi.StringTy {
		return nil, errors.New("parameter value is empty")
	}

	// Handle fixed bytes (e.g., bytes32)
	if abiType.T == abi.FixedBytesTy {
		if !strings.HasPrefix(valueStr, "0x") {
			return nil, fmt.Errorf("expected hex string for %s, got: %s", abiType.String(), valueStr)
		}
		raw, err := hex.DecodeString(valueStr[2:])
		if err != nil {
			return nil, err
		}
		if len(raw) != abiType.Size {
			return nil, fmt.Errorf("expected %d bytes for %s, got %d", abiType.Size, abiType, len(raw))
		}
		arrayInterface, err := abi.ReadFixedBytes(*abiType, raw)
		if err != nil {
			return nil, err
		}
		return arrayInterface, nil
	}

	switch abiType.T {
	case abi.IntTy, abi.UintTy:
		value, ok := new(big.Int).SetString(valueStr, 10)
		if !ok {
			return nil, fmt.Errorf("invalid %s value %q", abiType, valueStr)
		}
		signed := abiType.T == abi.IntTy
		width := abiType.Size
		if signed {
			width--
		}
		limit := new(big.Int).Lsh(big.NewInt(1), uint(width))
		if value.Cmp(limit) >= 0 || (!signed && value.Sign() < 0) || (signed && value.Cmp(new(big.Int).Neg(limit)) < 0) {
			return nil, fmt.Errorf("value %s is out of range for %s", value, abiType)
		}
		target := reflect.New(abiType.GetType()).Elem()
		if target.Kind() == reflect.Pointer {
			return value, nil
		}
		if signed {
			target.SetInt(value.Int64())
		} else {
			target.SetUint(value.Uint64())
		}
		return target.Interface(), nil

	case abi.AddressTy:
		var address common.Address
		if err := address.UnmarshalText([]byte(valueStr)); err != nil {
			return nil, err
		}
		return address, nil

	case abi.ArrayTy, abi.SliceTy, abi.TupleTy:
		var entries []any
		if given, ok := p.Value.([]any); ok {
			entries = given
		} else {
			decoder := json.NewDecoder(strings.NewReader(valueStr))
			decoder.UseNumber()
			if err := decoder.Decode(&entries); err != nil {
				return nil, fmt.Errorf("expected a JSON array for %s: %w", abiType, err)
			}
		}
		var result reflect.Value
		switch abiType.T {
		case abi.SliceTy:
			result = reflect.MakeSlice(abiType.GetType(), len(entries), len(entries))
		case abi.ArrayTy:
			if len(entries) != abiType.Size {
				return nil, fmt.Errorf("expected %d entries for %s", abiType.Size, abiType)
			}
			result = reflect.New(abiType.GetType()).Elem()
		case abi.TupleTy:
			if len(entries) != len(abiType.TupleElems) {
				return nil, fmt.Errorf("expected %d tuple entries for %s", len(abiType.TupleElems), abiType)
			}
			result = reflect.New(abiType.GetType()).Elem()
		}
		for i, entry := range entries {
			elementType := abiType.Elem
			if abiType.T == abi.TupleTy {
				elementType = abiType.TupleElems[i]
			}
			parameter := Parameter{Value: entry}
			value, err := parameter.AbiType(elementType)
			if err != nil {
				return nil, fmt.Errorf("element %d of %s: %w", i, abiType, err)
			}
			if abiType.T == abi.TupleTy {
				result.Field(i).Set(reflect.ValueOf(value))
			} else {
				result.Index(i).Set(reflect.ValueOf(value))
			}
		}
		return result.Interface(), nil
	}

	// Handle booleans
	if abiType.T == abi.BoolTy {
		switch valueStr {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
		return nil, fmt.Errorf("invalid boolean value: %s", valueStr)
	}

	// Handle strings
	if abiType.T == abi.StringTy {
		return valueStr, nil
	}

	if abiType.T == abi.FunctionTy {
		raw, err := hex.DecodeString(strings.TrimPrefix(valueStr, "0x"))
		if err != nil {
			return nil, err
		}
		function := [common.AddressLength + 4]byte{}
		if len(raw) != len(function) {
			return nil, fmt.Errorf("expected %d bytes for function, got %d", len(function), len(raw))
		}
		copy(function[:], raw)
		return function, nil
	}

	// Handle dynamic bytes
	if abiType.T == abi.BytesTy {
		if !strings.HasPrefix(valueStr, "0x") {
			return nil, fmt.Errorf("expected hex string for bytes, got: %s", valueStr)
		}
		return hex.DecodeString(valueStr[2:])
	}

	return nil, fmt.Errorf("unsupported type: %s", abiType.String())
}

// EXISTING_CODE
