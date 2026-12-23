// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"syscall"
	"unsafe"
)

var layoutDLL = syscall.NewLazyDLL("kernel32.dll")
var layoutQPC = layoutDLL.NewProc("QueryPerformanceCounter")
var layoutQPF = layoutDLL.NewProc("QueryPerformanceFrequency")
var layoutFrequency = layoutQuery(layoutQPF)

func layoutQuery(f *syscall.LazyProc) int64 {
	var count int64
	r, _, _ := f.Call(uintptr(unsafe.Pointer(&count)))
	if r == 0 {
		panic("counter failure")
	}
	return count
}
func layoutNano() int64 {
	x := layoutQuery(layoutQPC)
	return x/layoutFrequency*1e9 + (x%layoutFrequency)*1e9/layoutFrequency
}
