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

package ethclient

import "testing"

func TestDefaultDialURL(t *testing.T) {
	if DefaultDialURL != "http://127.0.0.1:8545" {
		t.Fatalf("unexpected DefaultDialURL %s", DefaultDialURL)
	}
	if DefaultAuthDialURL != "http://127.0.0.1:8551" {
		t.Fatalf("unexpected DefaultAuthDialURL %s", DefaultAuthDialURL)
	}
}
