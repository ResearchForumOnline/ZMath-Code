//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import "fmt"

func fiveTap(body []instruction, loads map[int]string, idx, step, sum, result int) string {
	src, k, m, ok := recognizeFilter(body, loads, idx, result)
	if !ok {
		return ""
	}
	// Leave at least one scalar iteration to set the final temporaries.
	return fmt.Sprintf(`#if defined(ZM_FILTER)
if(r%d==1 && repeat>ZM_FILTER){
    I blocks=(repeat-1)/ZM_FILTER;
    r%d=(I)((U)r%d+zm_filter5(%s,blocks,%d,%d));
    repeat-=blocks*ZM_FILTER; r%d+=blocks*ZM_FILTER;
}
#endif
`, step, sum, sum, loads[src], k, m, idx)
}
