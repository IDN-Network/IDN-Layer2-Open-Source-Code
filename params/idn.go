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

package params

// IDN default endpoints and ports used by local development nodes.
// These values are documentation for operators; they do not change consensus.
const (
	// DefaultRPCPort is the conventional HTTP JSON-RPC port.
	DefaultRPCPort = 8545
	// DefaultWSPort is the conventional WebSocket JSON-RPC port.
	DefaultWSPort = 8546
	// DefaultP2PPort is the conventional listener port for peer traffic.
	DefaultP2PPort = 30303
	// DefaultAuthPort is the conventional Engine API authenticated RPC port.
	DefaultAuthPort = 8551
	// DefaultRPCURL is the local HTTP JSON-RPC URL used by examples and tests.
	DefaultRPCURL = "http://127.0.0.1:8545"
	// DefaultAuthURL is the local Engine API authenticated RPC URL.
	DefaultAuthURL = "http://127.0.0.1:8551"
)

// IsWellKnownPort reports whether port is one of the documented IDN defaults.
func IsWellKnownPort(port int) bool {
	switch port {
	case DefaultRPCPort, DefaultWSPort, DefaultP2PPort, DefaultAuthPort:
		return true
	default:
		return false
	}
}
