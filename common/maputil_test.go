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

import "testing"

func TestMapHelpers(t *testing.T) {
	src := map[string]int{"a": 1, "b": 2}
	if len(MapKeys(src)) != 2 || len(MapValues(src)) != 2 {
		t.Fatal("keys/values length")
	}
	cloned := CloneMap(src)
	cloned["a"] = 9
	if src["a"] != 1 {
		t.Fatal("clone should be independent")
	}
	if CloneMap[string, int](nil) != nil {
		t.Fatal("nil clone")
	}
	merged := MergeMaps(map[string]int{"a": 1}, map[string]int{"a": 3, "c": 4})
	if merged["a"] != 3 || merged["c"] != 4 {
		t.Fatalf("merge: %#v", merged)
	}
}
