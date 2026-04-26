package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

type fakeRefresher struct {
	gotArgs helperclient.HostlistsRefreshArgs
	result  *helperclient.HostlistsRefreshResult
	err     error
}

func (f *fakeRefresher) HostlistsRefresh(_ context.Context, args helperclient.HostlistsRefreshArgs) (*helperclient.HostlistsRefreshResult, error) {
	f.gotArgs = args
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func newHostlistsTestHandlers(t *testing.T, dir string) *Handlers {
	t.Helper()
	return &Handlers{
		Log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		HostlistsDir: dir,
	}
}

func TestAPIHostlistsIndex_ListsInstalledAndMissing(t *testing.T) {
	dir := t.TempDir()
	// Install two canonical files, leave the rest absent.
	if err := os.WriteFile(filepath.Join(dir, "YSFHosts.txt"), []byte("1;YSF001;1.2.3.4;42000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "DMR_Hosts.txt"), []byte("BM_1234 bm 1.2.3.4 62031 password\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := newHostlistsTestHandlers(t, dir)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/hostlists", nil)
	rec := httptest.NewRecorder()
	h.APIHostlistsIndex(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		Upstream string               `json:"upstream"`
		Files    []HostlistIndexEntry `json:"files"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Upstream != helperclient.UpstreamURL {
		t.Errorf("upstream=%q", out.Upstream)
	}
	if len(out.Files) != len(helperclient.CanonicalHostFiles) {
		t.Fatalf("files=%d want %d", len(out.Files), len(helperclient.CanonicalHostFiles))
	}
	var installed, missing int
	for _, f := range out.Files {
		if f.Installed {
			installed++
			if f.SHA256Hex == "" {
				t.Errorf("installed %s missing sha256", f.Name)
			}
		} else {
			missing++
		}
	}
	if installed != 2 {
		t.Errorf("installed=%d want 2", installed)
	}
	if missing != len(helperclient.CanonicalHostFiles)-2 {
		t.Errorf("missing=%d want %d", missing, len(helperclient.CanonicalHostFiles)-2)
	}
}

func TestAPIHostlistGet_UnknownName(t *testing.T) {
	dir := t.TempDir()
	h := newHostlistsTestHandlers(t, dir)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/hostlists/bogus.txt", nil)
	req.SetPathValue("name", "bogus.txt")
	rec := httptest.NewRecorder()
	h.APIHostlistGet(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status=%d", rec.Code)
	}
}

func TestAPIHostlistGet_NotInstalled(t *testing.T) {
	dir := t.TempDir()
	h := newHostlistsTestHandlers(t, dir)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/hostlists/YSFHosts.txt", nil)
	req.SetPathValue("name", "YSFHosts.txt")
	rec := httptest.NewRecorder()
	h.APIHostlistGet(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAPIHostlistGet_ParsesYSF(t *testing.T) {
	dir := t.TempDir()
	body := "# comment header\n" +
		"00001;YSF-TEST;1.2.3.4;42000;US-East\n" +
		"00002;YSF-OTHER;2.3.4.5;42001;US-West\n"
	if err := os.WriteFile(filepath.Join(dir, "YSFHosts.txt"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	h := newHostlistsTestHandlers(t, dir)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/hostlists/YSFHosts.txt", nil)
	req.SetPathValue("name", "YSFHosts.txt")
	rec := httptest.NewRecorder()
	h.APIHostlistGet(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		Name  string        `json:"name"`
		Count int           `json:"count"`
		Rows  []HostlistRow `json:"rows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Count != 2 {
		t.Fatalf("count=%d rows=%+v", out.Count, out.Rows)
	}
	if out.Rows[0].ID != "00001" || out.Rows[0].Name != "YSF-TEST" || out.Rows[0].Address != "1.2.3.4" || out.Rows[0].Port != "42000" {
		t.Errorf("row0=%+v", out.Rows[0])
	}
}

func TestAPIHostlistGet_ParsesP25Whitespace(t *testing.T) {
	dir := t.TempDir()
	body := "# header\n" +
		"10100 TG-100 203.0.113.5 41000\n" +
		"10101 TG-101 203.0.113.6 41001\n"
	if err := os.WriteFile(filepath.Join(dir, "P25Hosts.txt"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	h := newHostlistsTestHandlers(t, dir)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/hostlists/P25Hosts.txt", nil)
	req.SetPathValue("name", "P25Hosts.txt")
	rec := httptest.NewRecorder()
	h.APIHostlistGet(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		Count int           `json:"count"`
		Rows  []HostlistRow `json:"rows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Count != 2 {
		t.Fatalf("count=%d rows=%+v", out.Count, out.Rows)
	}
	if out.Rows[1].ID != "10101" || out.Rows[1].Address != "203.0.113.6" {
		t.Errorf("row1=%+v", out.Rows[1])
	}
}

func TestAPIHostlistsRefresh_NoHelper(t *testing.T) {
	dir := t.TempDir()
	h := newHostlistsTestHandlers(t, dir)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/hostlists/refresh", nil)
	rec := httptest.NewRecorder()
	h.APIHostlistsRefresh(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status=%d", rec.Code)
	}
}

func TestAPIHostlistsRefresh_InvokesHelperAndPublishesSSE(t *testing.T) {
	dir := t.TempDir()
	h := newHostlistsTestHandlers(t, dir)
	fr := &fakeRefresher{result: &helperclient.HostlistsRefreshResult{
		JobID:           "job-1",
		FilesUpdated:    []string{"YSFHosts.txt", "DMR_Hosts.txt"},
		BytesDownloaded: 12345,
		SHA256Verified:  true,
		DurationMs:      42,
	}}
	h.HelperHostlists = fr
	h.SSE = sse.NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))

	body := `{"force":true,"files":["YSFHosts.txt","DMR_Hosts.txt"]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/hostlists/refresh", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.APIHostlistsRefresh(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !fr.gotArgs.Force {
		t.Error("helper didn't receive force=true")
	}
	if len(fr.gotArgs.Files) != 2 {
		t.Errorf("helper got files=%v", fr.gotArgs.Files)
	}
	var out helperclient.HostlistsRefreshResult
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.JobID != "job-1" || !out.SHA256Verified {
		t.Errorf("result=%+v", out)
	}
}

func TestAPIHostlistsRefresh_HelperError(t *testing.T) {
	dir := t.TempDir()
	h := newHostlistsTestHandlers(t, dir)
	h.HelperHostlists = &fakeRefresher{err: errors.New("sha256 mismatch on YSFHosts.txt")}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/hostlists/refresh", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.APIHostlistsRefresh(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "sha256 mismatch") {
		t.Errorf("body missing error: %s", rec.Body.String())
	}
}

func TestEventsHostlistsRefresh_NoHub(t *testing.T) {
	dir := t.TempDir()
	h := newHostlistsTestHandlers(t, dir)

	req := httptest.NewRequest(http.MethodGet, "/events/hostlists-refresh", nil)
	rec := httptest.NewRecorder()
	h.EventsHostlistsRefresh(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status=%d", rec.Code)
	}
}

func TestParseHostlist_DMRCapturesColumns(t *testing.T) {
	rows := parseHostlist("DMR_Hosts.txt", "# comment\nXLX_001 xlx 10.0.0.1 62030 password\nBM_3100 bm 10.0.0.2 62031 password\n")
	if len(rows) != 2 {
		t.Fatalf("rows=%+v", rows)
	}
	if rows[0].ID != "XLX_001" || rows[0].Address != "10.0.0.1" || rows[0].Port != "62030" {
		t.Errorf("row0=%+v", rows[0])
	}
	if rows[1].ID != "BM_3100" {
		t.Errorf("row1=%+v", rows[1])
	}
}

func TestParseHostlist_DStarReflectors(t *testing.T) {
	rows := parseHostlist("DCS_Hosts.txt", "# header\nDCS001 1.2.3.4 30051\nREF001 2.3.4.5 20001\n")
	if len(rows) != 2 {
		t.Fatalf("rows=%+v", rows)
	}
	if rows[0].ID != "DCS001" || rows[0].Address != "1.2.3.4" || rows[0].Port != "30051" {
		t.Errorf("row0=%+v", rows[0])
	}
}

func TestSortedCanonicalNames_Stable(t *testing.T) {
	got := SortedCanonicalNames()
	if len(got) != len(helperclient.CanonicalHostFiles) {
		t.Fatalf("len=%d want %d", len(got), len(helperclient.CanonicalHostFiles))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] > got[i] {
			t.Errorf("not sorted: %q then %q", got[i-1], got[i])
		}
	}
}
