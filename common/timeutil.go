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
	"fmt"
	"time"
)

// UnixSeconds returns the current Unix time in whole seconds.
func UnixSeconds() int64 {
	return time.Now().Unix()
}

// UnixMillis returns the current Unix time in milliseconds.
func UnixMillis() int64 {
	return time.Now().UnixMilli()
}

// SecondsToMillis converts whole seconds to milliseconds.
func SecondsToMillis(seconds int64) int64 {
	return seconds * 1000
}

// MillisToSeconds converts milliseconds to whole seconds, truncating toward zero.
func MillisToSeconds(millis int64) int64 {
	return millis / 1000
}

// IsExpired reports whether deadlineUnixMillis is at or before the current time.
func IsExpired(deadlineUnixMillis int64) bool {
	return UnixMillis() >= deadlineUnixMillis
}

// FormatDuration renders d as a compact "HhMmSs" string, omitting empty higher
// units. Negative durations are prefixed with a minus sign.
func FormatDuration(d time.Duration) string {
	sign := ""
	if d < 0 {
		sign = "-"
		d = -d
	}
	total := int64(d / time.Second)
	hours := total / 3600
	minutes := (total % 3600) / 60
	seconds := total % 60
	switch {
	case hours > 0:
		return fmt.Sprintf("%s%dh%dm%ds", sign, hours, minutes, seconds)
	case minutes > 0:
		return fmt.Sprintf("%s%dm%ds", sign, minutes, seconds)
	default:
		return fmt.Sprintf("%s%ds", sign, seconds)
	}
}
