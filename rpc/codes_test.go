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

import "testing"

func TestErrorCodeClassification(t *testing.T) {
	if !IsStandardErrorCode(CodeInvalidParams) || IsStandardErrorCode(-32000) {
		t.Fatal("standard code classification")
	}
	if !IsApplicationErrorCode(-32000) || !IsApplicationErrorCode(-32099) {
		t.Fatal("application range should include bounds")
	}
	if IsApplicationErrorCode(-32100) || IsApplicationErrorCode(CodeInternalError) {
		t.Fatal("application range mismatch")
	}
	if ErrorCodeName(CodeMethodNotFound) != "method not found" {
		t.Fatal("standard name")
	}
	if ErrorCodeName(-32001) != "application error" || ErrorCodeName(1) != "unknown error" {
		t.Fatal("fallback names")
	}
}
