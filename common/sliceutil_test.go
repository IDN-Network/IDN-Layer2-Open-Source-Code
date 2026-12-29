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
	"reflect"
	"testing"
)

func TestChunkSlice(t *testing.T) {
	got := ChunkSlice([]int{1, 2, 3, 4, 5}, 2)
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
	if ChunkSlice([]int{1}, 0) != nil {
		t.Fatal("non-positive size should yield nil")
	}
}

func TestUniqueFilterMapContains(t *testing.T) {
	if got := UniqueSlice([]string{"a", "b", "a", "c", "b"}); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("unique: %#v", got)
	}
	if got := FilterSlice([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 }); !reflect.DeepEqual(got, []int{2, 4}) {
		t.Fatalf("filter: %#v", got)
	}
	if got := MapSlice([]int{1, 2, 3}, func(v int) int { return v * 2 }); !reflect.DeepEqual(got, []int{2, 4, 6}) {
		t.Fatalf("map: %#v", got)
	}
	if !ContainsSlice([]int{1, 2, 3}, 2) || ContainsSlice([]int{1, 2, 3}, 9) {
		t.Fatal("contains mismatch")
	}
}
