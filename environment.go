//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"os"
	"strings"
)

// Only pass explicit OS, display and toolchain settings, never a copy of
// the agent's environment. Tools still run with the current user's rights.
func toolEnvironment(browser bool) []string {
	names := strings.Fields("PATH HOME USER LOGNAME USERNAME USERPROFILE HOMEDRIVE HOMEPATH APPDATA LOCALAPPDATA PROGRAMDATA PROGRAMFILES PROGRAMFILES(X86) PROGRAMW6432 SYSTEMROOT WINDIR COMSPEC PATHEXT TEMP TMP TMPDIR LANG LC_ALL LC_CTYPE XDG_CONFIG_HOME XDG_CACHE_HOME XDG_DATA_HOME XDG_RUNTIME_DIR")
	if browser {
		names = append(names, strings.Fields("DISPLAY WAYLAND_DISPLAY XAUTHORITY XDG_SESSION_TYPE XDG_CURRENT_DESKTOP DBUS_SESSION_BUS_ADDRESS DESKTOP_SESSION XDG_DATA_DIRS")...)
	} else {
		names = append(names, strings.Fields("GOROOT GOCACHE GOPATH GOMODCACHE GOMAXPROCS SDKROOT DEVELOPER_DIR MACOSX_DEPLOYMENT_TARGET ZIG_GLOBAL_CACHE_DIR ZIG_LOCAL_CACHE_DIR INCLUDE LIB LIBPATH VCTOOLSINSTALLDIR WINDOWSSDKDIR WINDOWSSDKVERSION")...)
	}
	result := make([]string, 0, len(names))
	for _, name := range names {
		if v, ok := os.LookupEnv(name); ok {
			result = append(result, name+"="+v)
		}
	}
	return result
}
