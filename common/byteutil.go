// Copyright 2025 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package common

import "fmt"

// ReverseBytes returns a new slice with the bytes of b in reverse order.
// The input is left unmodified.
func ReverseBytes(b []byte) []byte {
	out := make([]byte, len(b))
	for i := range b {
		out[len(b)-1-i] = b[i]
	}
	return out
}

// ConcatBytes concatenates the provided slices into a single new slice.
func ConcatBytes(slices ...[]byte) []byte {
	total := 0
	for _, s := range slices {
		total += len(s)
	}
	out := make([]byte, 0, total)
	for _, s := range slices {
		out = append(out, s...)
	}
	return out
}

// IsZeroBytes reports whether every byte in b is zero. An empty slice is
// considered all-zero.
func IsZeroBytes(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

// XORBytes returns the byte-wise XOR of a and b. It returns an error if the
// two slices do not have the same length.
func XORBytes(a, b []byte) ([]byte, error) {
	if len(a) != len(b) {
		return nil, fmt.Errorf("XORBytes: length mismatch %d != %d", len(a), len(b))
	}
	out := make([]byte, len(a))
	for i := range a {
		out[i] = a[i] ^ b[i]
	}
	return out, nil
}

// HasHexPrefix reports whether s begins with the "0x" or "0X" prefix.
func HasHexPrefix(s string) bool {
	return has0xPrefix(s)
}

// StripHexPrefix returns s without a leading "0x" or "0X" prefix, if present.
func StripHexPrefix(s string) string {
	if has0xPrefix(s) {
		return s[2:]
	}
	return s
}

// EnsureHexPrefix returns s with a leading "0x" prefix, adding one only if it
// is not already present.
func EnsureHexPrefix(s string) string {
	if has0xPrefix(s) {
		return s
	}
	return "0x" + s
}
