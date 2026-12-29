// Copyright 2026 The go-ethereum Authors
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
	"math"
	"testing"
)

func TestClampAndMinMaxAbs(t *testing.T) {
	if got := ClampInt64(5, 0, 10); got != 5 {
		t.Fatalf("ClampInt64 in range: got %d", got)
	}
	if got := ClampInt64(-1, 0, 10); got != 0 {
		t.Fatalf("ClampInt64 below: got %d", got)
	}
	if got := ClampInt64(11, 10, 0); got != 10 {
		t.Fatalf("ClampInt64 swapped bounds: got %d", got)
	}
	if MinInt64(3, 9) != 3 || MaxInt64(3, 9) != 9 {
		t.Fatal("MinInt64/MaxInt64 mismatch")
	}
	if AbsInt64(-7) != 7 || AbsInt64(7) != 7 || AbsInt64(math.MinInt64) != math.MinInt64 {
		t.Fatal("AbsInt64 mismatch")
	}
}

func TestSaturatingArithmetic(t *testing.T) {
	if SaturatingAddUint64(math.MaxUint64, 1) != math.MaxUint64 {
		t.Fatal("add should saturate")
	}
	if SaturatingAddUint64(2, 3) != 5 {
		t.Fatal("add mismatch")
	}
	if SaturatingSubUint64(2, 5) != 0 {
		t.Fatal("sub should saturate at 0")
	}
	if SaturatingMulUint64(math.MaxUint64, 2) != math.MaxUint64 {
		t.Fatal("mul should saturate")
	}
	if SaturatingMulUint64(0, 9) != 0 {
		t.Fatal("mul by zero")
	}
	sum, overflow := AddOverflowUint64(math.MaxUint64, 1)
	if !overflow || sum != 0 {
		t.Fatalf("overflow add: sum=%d overflow=%v", sum, overflow)
	}
	sum, overflow = AddOverflowUint64(4, 5)
	if overflow || sum != 9 {
		t.Fatalf("normal add: sum=%d overflow=%v", sum, overflow)
	}
}
