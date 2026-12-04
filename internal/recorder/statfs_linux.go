package recorder

import "syscall"

// blockSize returns the filesystem block size; Linux reports it as int64.
func blockSize(st *syscall.Statfs_t) uint64 {
	return uint64(st.Bsize) //nolint:gosec // block size is positive
}
