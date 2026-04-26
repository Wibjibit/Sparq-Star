package sysinfo

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestParseMountinfo_FiltersVirtualFS(t *testing.T) {
	points, err := parseMountinfo("testdata/proc-fixtures/mountinfo-mixed/proc/self/mountinfo")
	if err != nil {
		t.Fatalf("parseMountinfo: %v", err)
	}
	// Expect /, /boot, /mnt/data (ext4 + vfat + btrfs). sysfs, tmpfs, overlay
	// must all be filtered out.
	got := append([]string(nil), points...)
	sort.Strings(got)
	want := []string{"/", "/boot", "/mnt/data"}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseMountinfo = %v, want %v", got, want)
	}
}

func TestParseMountinfo_HostA(t *testing.T) {
	points, err := parseMountinfo(filepath.Join(hostAFixture, "proc", "self", "mountinfo"))
	if err != nil {
		t.Fatalf("parseMountinfo: %v", err)
	}
	sort.Strings(points)
	want := []string{"/", "/boot"}
	sort.Strings(want)
	if !reflect.DeepEqual(points, want) {
		t.Errorf("host-A real mounts = %v, want %v", points, want)
	}
}

func TestParseMountinfo_MissingFile(t *testing.T) {
	// Missing mountinfo degrades to nil, not error, so Snapshot still works
	// on dev hosts without a Linux /proc tree.
	pts, err := parseMountinfo("testdata/does-not-exist/mountinfo")
	if err != nil {
		t.Errorf("expected nil err, got %v", err)
	}
	if len(pts) != 0 {
		t.Errorf("want empty, got %v", pts)
	}
}

func TestSplitMountinfo(t *testing.T) {
	cases := []struct {
		name  string
		line  string
		point string
		fs    string
		ok    bool
	}{
		{
			name:  "ext4_root",
			line:  "28 1 179:2 / / rw,noatime shared:1 - ext4 /dev/mmcblk0p2 rw",
			point: "/",
			fs:    "ext4",
			ok:    true,
		},
		{
			name:  "tmpfs_run",
			line:  "31 28 0:30 / /run rw,nosuid shared:5 - tmpfs tmpfs rw,size=740720k",
			point: "/run",
			fs:    "tmpfs",
			ok:    true,
		},
		{
			name: "no_dash_separator",
			line: "bogus line with no dash",
			ok:   false,
		},
		{
			name: "too_few_head_fields",
			line: "1 2 3 4 - ext4 /dev/x rw",
			ok:   false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, fs, ok := splitMountinfo(c.line)
			if ok != c.ok {
				t.Fatalf("ok = %v, want %v", ok, c.ok)
			}
			if !ok {
				return
			}
			if p != c.point || fs != c.fs {
				t.Errorf("got (%q,%q), want (%q,%q)", p, fs, c.point, c.fs)
			}
		})
	}
}

// TestReadDisk_LinuxOnly exercises the full statfs path. On non-Linux dev
// hosts readDiskAt returns an empty slice (statfs stub) and this test still
// passes because we point it at a mountinfo-only fixture.
func TestReadDisk_LinuxFixtureParses(t *testing.T) {
	// We can't meaningfully statfs fake mount points, so this test only
	// asserts the mountinfo-parse side of readDiskAt. Under Linux the extra
	// statfs step filters all rows (no real mount under the fixture root)
	// which is fine — we're proving "no crash, no error".
	_, err := readDiskAt(hostAFixture)
	if err != nil {
		t.Fatalf("readDiskAt fixture: %v", err)
	}
}

// TestReadDisk_RealRootLinux is a smoke test against the host filesystem —
// only meaningful on Linux, where statfs works and / is mounted. On Windows
// dev machines this test is a no-op because the stub returns empty.
func TestReadDisk_RealRoot_NoError(t *testing.T) {
	mounts, err := readDiskAt("/")
	if err != nil {
		t.Fatalf("readDiskAt real root: %v", err)
	}
	// Can't assert what's on the dev box, only that we got a deterministic
	// sorted slice back.
	for i := 1; i < len(mounts); i++ {
		if mounts[i-1].Mount > mounts[i].Mount {
			t.Errorf("mounts not sorted: %v", mounts)
		}
	}
}

// Ensure the fixture file is the one our other tests also point at — if a
// developer rewrites it, this keeps the failure message close to the change.
func TestHostAMountinfoExists(t *testing.T) {
	if _, err := os.Stat(filepath.Join(hostAFixture, "proc", "self", "mountinfo")); err != nil {
		t.Fatalf("host-A mountinfo fixture missing: %v", err)
	}
}
