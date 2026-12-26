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

import "math/big"

// Unit denominators used throughout the Layer2 client.
var (
	// Wei is the smallest denomination: 1 wei.
	Wei = big.NewInt(1)
	// Gwei is 10^9 wei.
	Gwei = big.NewInt(1_000_000_000)
	// Ether is 10^18 wei.
	Ether = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
)

// WeiToGwei converts a wei amount to gwei as a rational float.
func WeiToGwei(wei *big.Int) *big.Float {
	return new(big.Float).Quo(new(big.Float).SetInt(wei), new(big.Float).SetInt(Gwei))
}

// WeiToEther converts a wei amount to ether as a rational float.
func WeiToEther(wei *big.Int) *big.Float {
	return new(big.Float).Quo(new(big.Float).SetInt(wei), new(big.Float).SetInt(Ether))
}

// GweiToWei converts a whole-number gwei amount into wei.
func GweiToWei(gwei *big.Int) *big.Int {
	return new(big.Int).Mul(gwei, Gwei)
}

// EtherToWei converts a whole-number ether amount into wei.
func EtherToWei(ether *big.Int) *big.Int {
	return new(big.Int).Mul(ether, Ether)
}
