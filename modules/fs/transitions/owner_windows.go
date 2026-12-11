//go:build windows

package transitions

import "os"

func addOwner(map[string]interface{}, os.FileInfo) {}
