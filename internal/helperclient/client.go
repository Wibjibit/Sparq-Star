// Package helperclient speaks line-delimited JSON over the sparq-helper
// Unix-domain socket. Each call dials, writes one request line, reads one
// response line, then closes. The helper's command set is the closed enum
// documented in Plans/privilege-boundary.md.
package helperclient

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

const (
	dialTimeout = 2 * time.Second
	callTimeout = 5 * time.Second
)

type Client struct {
	socket string
	nextID atomic.Uint64
}

func New(socketPath string) *Client {
	return &Client{socket: socketPath}
}

type request struct {
	Cmd  string          `json:"cmd"`
	ID   uint64          `json:"id"`
	Args json.RawMessage `json:"args,omitempty"`
}

// response matches the Rust helper's wire format in helper/src/protocol.rs:
// {"ok":true,"id":<n>} on success, {"ok":false,"id":<n>,"error":"<text>"} on
// failure. The `error` field is a plain string — empty when unset — per
// Plans/api-contracts.md.
type response struct {
	ID    uint64          `json:"id"`
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"result,omitempty"`
}

// ConfigWriteArgs is the typed payload for the helper's ConfigWrite command.
// Mirrors helper/src/protocol.rs `ConfigWriteArgs`.
type ConfigWriteArgs struct {
	Writes    []ConfigWriteEntry `json:"writes"`
	RequestID string             `json:"request_id"`
}

type ConfigWriteEntry struct {
	Target  string `json:"target"`
	INI     string `json:"ini"`
	Restart string `json:"restart"`
}

type ConfigWriteResult struct {
	Applied   bool     `json:"applied"`
	Restarted []string `json:"restarted"`
	AuditIDs  []int64  `json:"audit_ids"`
}

// ConfigWrite issues a {"cmd":"config_write"} call and decodes the typed
// result payload. The helper either applies the whole cascade (two-phase
// staged commit) or rejects it; partial success is impossible by contract.
func (c *Client) ConfigWrite(ctx context.Context, args ConfigWriteArgs) (*ConfigWriteResult, error) {
	id := c.nextID.Add(1)
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("helperclient: marshal args: %w", err)
	}
	req := request{Cmd: "config_write", ID: id, Args: rawArgs}
	resp, err := c.call(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.ID != id {
		return nil, fmt.Errorf("helperclient: id mismatch: sent %d got %d", id, resp.ID)
	}
	if !resp.OK {
		msg := resp.Error
		if msg == "" {
			msg = "(no error message)"
		}
		return nil, fmt.Errorf("helperclient: config_write failed: %s", msg)
	}
	var out ConfigWriteResult
	if len(resp.Data) == 0 {
		return nil, errors.New("helperclient: config_write: empty result")
	}
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		return nil, fmt.Errorf("helperclient: config_write decode: %w", err)
	}
	return &out, nil
}

// Ping issues a {"cmd":"ping"} call and expects {"ok":true}. Used for liveness
// probing and as a smoke check from integration tests.
func (c *Client) Ping(ctx context.Context) error {
	id := c.nextID.Add(1)
	req := request{Cmd: "ping", ID: id}
	resp, err := c.call(ctx, req)
	if err != nil {
		return err
	}
	if resp.ID != id {
		return fmt.Errorf("helperclient: id mismatch: sent %d got %d", id, resp.ID)
	}
	if !resp.OK {
		msg := resp.Error
		if msg == "" {
			msg = "(no error message)"
		}
		return fmt.Errorf("helperclient: ping failed: %s", msg)
	}
	return nil
}

func (c *Client) call(ctx context.Context, req request) (response, error) {
	var resp response

	if c.socket == "" {
		return resp, errors.New("helperclient: no socket path configured")
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(callTimeout)
	}

	d := net.Dialer{Timeout: dialTimeout}
	conn, err := d.DialContext(ctx, "unix", c.socket)
	if err != nil {
		return resp, fmt.Errorf("helperclient: dial %s: %w", c.socket, err)
	}
	defer conn.Close()

	if err := conn.SetDeadline(deadline); err != nil {
		return resp, fmt.Errorf("helperclient: set deadline: %w", err)
	}

	line, err := json.Marshal(req)
	if err != nil {
		return resp, fmt.Errorf("helperclient: marshal: %w", err)
	}
	line = append(line, '\n')
	if _, err := conn.Write(line); err != nil {
		return resp, fmt.Errorf("helperclient: write: %w", err)
	}

	r := bufio.NewReader(conn)
	raw, err := r.ReadBytes('\n')
	if err != nil {
		return resp, fmt.Errorf("helperclient: read: %w", err)
	}

	if err := json.Unmarshal(raw, &resp); err != nil {
		return resp, fmt.Errorf("helperclient: unmarshal: %w", err)
	}
	return resp, nil
}
