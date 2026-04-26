package dmr

import (
	"io"
	"os"
)

// statFile returns the current size of path, or an error on stat failure.
// Factored out so tests can substitute their own file fixtures.
func statFile(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

// readTail reads bytes [from, EOF) from path. Returns the newly-read chunk,
// the new file size (EOF offset), and any I/O error.
func readTail(path string, from int64) ([]byte, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, from, err
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return nil, from, err
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return nil, from, err
	}
	return buf, from + int64(len(buf)), nil
}
