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

package rpc

// Standard JSON-RPC 2.0 error codes used by the IDN Layer2 RPC surface.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
)

// IsStandardErrorCode reports whether code is one of the JSON-RPC 2.0 reserved codes.
func IsStandardErrorCode(code int) bool {
	switch code {
	case CodeParseError, CodeInvalidRequest, CodeMethodNotFound, CodeInvalidParams, CodeInternalError:
		return true
	default:
		return false
	}
}

// IsApplicationErrorCode reports whether code sits in the implementation-defined
// server error range reserved by JSON-RPC 2.0 (-32000 to -32099).
func IsApplicationErrorCode(code int) bool {
	return code <= -32000 && code >= -32099
}

// ErrorCodeName returns a short label for a JSON-RPC error code.
func ErrorCodeName(code int) string {
	switch code {
	case CodeParseError:
		return "parse error"
	case CodeInvalidRequest:
		return "invalid request"
	case CodeMethodNotFound:
		return "method not found"
	case CodeInvalidParams:
		return "invalid params"
	case CodeInternalError:
		return "internal error"
	default:
		if IsApplicationErrorCode(code) {
			return "application error"
		}
		return "unknown error"
	}
}
