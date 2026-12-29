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

import "math"

// ClampInt64 returns value constrained to the inclusive range [min, max].
// If min is greater than max the two bounds are swapped.
func ClampInt64(value, min, max int64) int64 {
	if min > max {
		min, max = max, min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// MinInt64 returns the smaller of a and b.
func MinInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// MaxInt64 returns the larger of a and b.
func MaxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// AbsInt64 returns the absolute value of v. math.MinInt64 is returned unchanged
// because its negation is not representable as an int64.
func AbsInt64(v int64) int64 {
	if v == math.MinInt64 {
		return v
	}
	if v < 0 {
		return -v
	}
	return v
}

// SaturatingAddUint64 returns a+b, or math.MaxUint64 if the addition overflows.
func SaturatingAddUint64(a, b uint64) uint64 {
	if a > math.MaxUint64-b {
		return math.MaxUint64
	}
	return a + b
}

// SaturatingSubUint64 returns a-b, or 0 if the subtraction would underflow.
func SaturatingSubUint64(a, b uint64) uint64 {
	if a < b {
		return 0
	}
	return a - b
}

// SaturatingMulUint64 returns a*b, or math.MaxUint64 if the multiplication overflows.
func SaturatingMulUint64(a, b uint64) uint64 {
	if a == 0 || b == 0 {
		return 0
	}
	if a > math.MaxUint64/b {
		return math.MaxUint64
	}
	return a * b
}

// AddOverflowUint64 returns a+b and reports whether the addition overflowed.
func AddOverflowUint64(a, b uint64) (uint64, bool) {
	sum := a + b
	return sum, sum < a
}
