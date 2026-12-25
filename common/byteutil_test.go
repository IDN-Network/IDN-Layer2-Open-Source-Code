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

import (
	"bytes"
	"testing"
)

func TestReverseBytes(t *testing.T) {
	in := []byte{1, 2, 3, 4}
	got := ReverseBytes(in)
	if !bytes.Equal(got, []byte{4, 3, 2, 1}) {
		t.Fatalf("ReverseBytes = %v", got)
	}
	// The input must be left unmodified.
	if !bytes.Equal(in, []byte{1, 2, 3, 4}) {
		t.Fatalf("ReverseBytes mutated input: %v", in)
	}
}

func TestConcatBytes(t *testing.T) {
	got := ConcatBytes([]byte{1, 2}, nil, []byte{3}, []byte{4, 5})
	if !bytes.Equal(got, []byte{1, 2, 3, 4, 5}) {
		t.Fatalf("ConcatBytes = %v", got)
	}
}

func TestIsZeroBytes(t *testing.T) {
	if !IsZeroBytes([]byte{0, 0, 0}) {
		t.Fatal("expected all-zero slice to be zero")
	}
	if !IsZeroBytes(nil) {
		t.Fatal("expected empty slice to be zero")
	}
	if IsZeroBytes([]byte{0, 1, 0}) {
		t.Fatal("expected non-zero slice to be non-zero")
	}
}

func TestXORBytes(t *testing.T) {
	got, err := XORBytes([]byte{0x0f, 0xa5}, []byte{0xf0, 0x5a})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte{0xff, 0xff}) {
		t.Fatalf("XORBytes = %x", got)
	}
	if _, err := XORBytes([]byte{1}, []byte{1, 2}); err == nil {
		t.Fatal("expected length mismatch error")
	}
}

func TestHexPrefixHelpers(t *testing.T) {
	if !HasHexPrefix("0xabc") || HasHexPrefix("abc") {
		t.Fatal("HasHexPrefix failed")
	}
	if StripHexPrefix("0Xabc") != "abc" || StripHexPrefix("abc") != "abc" {
		t.Fatal("StripHexPrefix failed")
	}
	if EnsureHexPrefix("abc") != "0xabc" || EnsureHexPrefix("0xabc") != "0xabc" {
		t.Fatal("EnsureHexPrefix failed")
	}
}
