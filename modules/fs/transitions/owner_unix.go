//go:build !windows

package transitions

import (
	"os"
	"syscall"
)

func addOwner(m map[string]interface{}, fi os.FileInfo) {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		m["uid"] = int(st.Uid)
		m["gid"] = int(st.Gid)
	}
}
