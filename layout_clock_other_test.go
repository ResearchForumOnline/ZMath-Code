//go:build !windows && !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "time"

var layoutEpoch = time.Now()

func layoutNano() int64 { return time.Since(layoutEpoch).Nanoseconds() }
