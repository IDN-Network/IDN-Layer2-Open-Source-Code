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
	"testing"
	"time"
)

func TestTimeConversions(t *testing.T) {
	if SecondsToMillis(3) != 3000 {
		t.Fatal("SecondsToMillis")
	}
	if MillisToSeconds(3500) != 3 {
		t.Fatal("MillisToSeconds")
	}
	if UnixMillis() < SecondsToMillis(UnixSeconds()) {
		t.Fatal("UnixMillis should be at least UnixSeconds*1000")
	}
	if !IsExpired(0) {
		t.Fatal("epoch deadline should be expired")
	}
	if IsExpired(UnixMillis() + 60_000) {
		t.Fatal("future deadline should not be expired")
	}
}

func TestFormatDuration(t *testing.T) {
	if got := FormatDuration(5 * time.Second); got != "5s" {
		t.Fatalf("got %s", got)
	}
	if got := FormatDuration(65 * time.Second); got != "1m5s" {
		t.Fatalf("got %s", got)
	}
	if got := FormatDuration(time.Hour + 2*time.Minute + 3*time.Second); got != "1h2m3s" {
		t.Fatalf("got %s", got)
	}
	if got := FormatDuration(-2 * time.Second); got != "-2s" {
		t.Fatalf("got %s", got)
	}
}
