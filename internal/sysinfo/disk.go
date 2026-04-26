package sysinfo

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Mount is one disk row in the JSON payload. Numbers are in MB to match the
// memory readers, so the UI can render a single "GiB/MiB" helper across
// fields without caring which slab of data it came from.
type Mount struct {
	Mount       string `json:"mount"`
	TotalMB     uint64 `json:"total_mb"`
	UsedMB      uint64 `json:"used_mb"`
	AvailableMB uint64 `json:"available_mb"`
}

// realFSTypes are the filesystem types the dashboard cares about. Everything
// else (tmpfs, devtmpfs, proc, sysfs, cgroup*, overlay, squashfs, …) is
// deliberately filtered so the disk panel doesn't drown in /run and /dev/shm.
var realFSTypes = map[string]struct{}{
	"ext4":  {},
	"ext3":  {},
	"ext2":  {},
	"vfat":  {},
	"btrfs": {},
	"xfs":   {},
	"f2fs":  {},
}

// ReadDisk reads /proc/self/mountinfo and stats every real mount on the live
// filesystem.
func ReadDisk() ([]Mount, error) {
	return readDiskAt("/")
}

// readDiskAt uses root/proc/self/mountinfo as its source of mounts, but still
// stats the mount targets under root so fixture tests work end-to-end if the
// caller populates real directories. In practice tests can only validate the
// mountinfo-parse+filter step cross-platform — statfs itself is Linux-only.
func readDiskAt(root string) ([]Mount, error) {
	points, err := parseMountinfo(filepath.Join(root, "proc", "self", "mountinfo"))
	if err != nil {
		return nil, err
	}

	out := make([]Mount, 0, len(points))
	for _, p := range points {
		target := filepath.Join(root, p)
		total, used, avail, ok, err := statfsMB(target)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		out = append(out, Mount{
			Mount:       p,
			TotalMB:     total,
			UsedMB:      used,
			AvailableMB: avail,
		})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Mount < out[j].Mount })
	return out, nil
}

// parseMountinfo returns the list of mount-points whose filesystem type is in
// realFSTypes, preserving mountinfo order. The /proc/self/mountinfo format is
// documented in proc(5); we only need fields 5 (mount point) and the fs type,
// which is the first field after the " - " separator.
func parseMountinfo(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("sysinfo: open %s: %w", path, err)
	}
	defer f.Close()

	var points []string
	seen := map[string]struct{}{}
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		point, fsType, ok := splitMountinfo(s.Text())
		if !ok {
			continue
		}
		if _, keep := realFSTypes[fsType]; !keep {
			continue
		}
		if _, dup := seen[point]; dup {
			continue
		}
		seen[point] = struct{}{}
		points = append(points, point)
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("sysinfo: scan %s: %w", path, err)
	}
	return points, nil
}

// splitMountinfo extracts the mount point (field 5) and fs type (first field
// after " - "). Format: "id parent major:minor root mountpoint mountopts... - fstype source superopts".
func splitMountinfo(line string) (point, fsType string, ok bool) {
	dash := strings.Index(line, " - ")
	if dash < 0 {
		return "", "", false
	}
	head := strings.Fields(line[:dash])
	if len(head) < 5 {
		return "", "", false
	}
	tail := strings.Fields(line[dash+3:])
	if len(tail) < 1 {
		return "", "", false
	}
	return head[4], tail[0], true
}
