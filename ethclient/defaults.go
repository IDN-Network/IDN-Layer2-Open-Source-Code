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

import "github.com/ethereum/go-ethereum/params"

// DefaultDialURL is the local JSON-RPC endpoint used when a caller does not
// supply an explicit URL. It mirrors params.DefaultRPCURL so examples and
// operator tooling share one documented default.
const DefaultDialURL = params.DefaultRPCURL

// DefaultAuthDialURL is the local Engine API authenticated RPC endpoint.
const DefaultAuthDialURL = params.DefaultAuthURL

// DialDefault connects a client to DefaultDialURL.
func DialDefault() (*Client, error) {
	return Dial(DefaultDialURL)
}

// DialAuthDefault connects a client to DefaultAuthDialURL.
func DialAuthDefault() (*Client, error) {
	return Dial(DefaultAuthDialURL)
}
