//go:build !linux

package recorder

import "syscall"

// blockSize returns the filesystem block size; other Unixes report it
// unsigned (uint32 on darwin).
func blockSize(st *syscall.Statfs_t) uint64 {
	return uint64(st.Bsize)
}
