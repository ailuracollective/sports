// Package gcp implements disk.Manager against the Compute Engine REST API.
//
// It is the only package that knows the Compute wire format; every other
// package depends on disk.Manager. Point Endpoint at a local emulator such as
// floci-gcp (http://localhost:4588) for development and tests.
package gcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/disk"
)

// Defaults for the adapter.
const (
	DefaultEndpoint = "http://localhost:4588"
	DefaultProject  = "floci-local"
	DefaultTimeout  = 30 * time.Second
	opPollInterval  = 200 * time.Millisecond
	opPollTimeout   = 30 * time.Second
)

// Config configures a Manager.
type Config struct {
	Endpoint   string
	Project    string
	HTTPClient *http.Client
}

// Validate checks the configuration.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Endpoint) == "" {
		return fmt.Errorf("gcp disk: endpoint is required")
	}
	if strings.TrimSpace(c.Project) == "" {
		return fmt.Errorf("gcp disk: project is required")
	}
	return nil
}

// Manager implements disk.Manager over the Compute REST API.
type Manager struct {
	endpoint string
	project  string
	client   *http.Client
}

// New validates cfg and returns a Manager.
func New(cfg Config) (*Manager, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: DefaultTimeout}
	}
	return &Manager{
		endpoint: strings.TrimRight(cfg.Endpoint, "/"),
		project:  cfg.Project,
		client:   client,
	}, nil
}

// --- wire types ---

type apiDisk struct {
	Name              string            `json:"name"`
	SizeGb            string            `json:"sizeGb"`
	Type              string            `json:"type"`
	Status            string            `json:"status"`
	CreationTimestamp string            `json:"creationTimestamp"`
	Labels            map[string]string `json:"labels"`
}

type apiOperation struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Error  *struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	} `json:"error"`
}

type listResponse struct {
	Items []apiDisk `json:"items"`
}

type aggregatedResponse struct {
	Items map[string]struct {
		Disks []apiDisk `json:"disks"`
	} `json:"items"`
}

// --- helpers ---

func (m *Manager) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = strings.NewReader(string(b))
	}
	req, err := http.NewRequestWithContext(ctx, method, m.endpoint+path, r)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", disk.ErrUnavailable, err)
	}
	return resp, nil
}

func (m *Manager) decodeError(resp *http.Response) error {
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return disk.ErrNotFound
	}
	if resp.StatusCode == http.StatusConflict {
		return disk.ErrConflict
	}
	if resp.StatusCode == http.StatusBadRequest {
		return disk.ErrInvalidDisk
	}
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 500 {
		return disk.ErrUnavailable
	}
	return fmt.Errorf("gcp disk: %d %s", resp.StatusCode, strings.TrimSpace(string(b)))
}

func toDisk(d apiDisk, zone string) disk.Disk {
	size, _ := strconv.ParseInt(d.SizeGb, 10, 64)
	created, _ := time.Parse(time.RFC3339, d.CreationTimestamp)
	dtype := d.Type
	if i := strings.LastIndex(dtype, "/"); i >= 0 {
		dtype = dtype[i+1:]
	}
	st := d.Status
	if st == "" {
		st = disk.DiskStatusReady
	}
	return disk.Disk{
		Name:      d.Name,
		Zone:      zone,
		SizeGB:    size,
		Type:      dtype,
		Status:    st,
		Labels:    d.Labels,
		CreatedAt: created.UTC(),
	}
}

func (m *Manager) waitOp(ctx context.Context, zone, opName string) error {
	deadline := time.Now().Add(opPollTimeout)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: operation timed out", disk.ErrUnavailable)
		}
		path := fmt.Sprintf("/compute/v1/projects/%s/zones/%s/operations/%s", m.project, zone, opName)
		resp, err := m.do(ctx, http.MethodGet, path, nil)
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			err := m.decodeError(resp)
			return err
		}
		var op apiOperation
		if err := json.NewDecoder(resp.Body).Decode(&op); err != nil {
			resp.Body.Close()
			return err
		}
		resp.Body.Close()
		if op.Status == "DONE" {
			if op.Error != nil && len(op.Error.Errors) > 0 {
				return fmt.Errorf("gcp disk: %s", op.Error.Errors[0].Message)
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(opPollInterval):
		}
	}
}

// --- Manager methods ---

// Create creates a disk through the Compute API.
func (m *Manager) Create(ctx context.Context, req disk.CreateRequest) (disk.Disk, error) {
	if err := disk.ValidateCreateRequest(req); err != nil {
		return disk.Disk{}, err
	}
	body := map[string]any{
		"name":   req.Name,
		"sizeGb": strconv.FormatInt(req.SizeGB, 10),
		"type":   fmt.Sprintf("zones/%s/diskTypes/%s", req.Zone, req.Type),
	}
	if len(req.Labels) > 0 {
		body["labels"] = req.Labels
	}
	path := fmt.Sprintf("/compute/v1/projects/%s/zones/%s/disks", m.project, req.Zone)
	resp, err := m.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return disk.Disk{}, err
	}
	if resp.StatusCode == http.StatusConflict {
		resp.Body.Close()
		return disk.Disk{}, disk.ErrAlreadyExists
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		err := m.decodeError(resp)
		// map conflict-like
		if resp.StatusCode == http.StatusConflict {
			return disk.Disk{}, disk.ErrAlreadyExists
		}
		return disk.Disk{}, err
	}
	var op apiOperation
	if err := json.NewDecoder(resp.Body).Decode(&op); err != nil {
		resp.Body.Close()
		return disk.Disk{}, err
	}
	resp.Body.Close()
	if op.Name != "" {
		if err := m.waitOp(ctx, req.Zone, op.Name); err != nil {
			return disk.Disk{}, err
		}
	}
	return m.Get(ctx, req.Name, req.Zone)
}

// Get fetches a disk.
func (m *Manager) Get(ctx context.Context, name, zone string) (disk.Disk, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(zone) == "" {
		return disk.Disk{}, disk.ErrInvalidDisk
	}
	path := fmt.Sprintf("/compute/v1/projects/%s/zones/%s/disks/%s", m.project, zone, url.PathEscape(name))
	resp, err := m.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return disk.Disk{}, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return disk.Disk{}, disk.ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		err := m.decodeError(resp)
		return disk.Disk{}, err
	}
	var d apiDisk
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		resp.Body.Close()
		return disk.Disk{}, err
	}
	resp.Body.Close()
	return toDisk(d, zone), nil
}

// Delete removes a disk.
func (m *Manager) Delete(ctx context.Context, name, zone string) error {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(zone) == "" {
		return disk.ErrInvalidDisk
	}
	path := fmt.Sprintf("/compute/v1/projects/%s/zones/%s/disks/%s", m.project, zone, url.PathEscape(name))
	resp, err := m.do(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return disk.ErrNotFound
	}
	if resp.StatusCode == http.StatusConflict {
		resp.Body.Close()
		return disk.ErrConflict
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusNoContent {
		err := m.decodeError(resp)
		return err
	}
	var op apiOperation
	if err := json.NewDecoder(resp.Body).Decode(&op); err == nil && op.Name != "" {
		resp.Body.Close()
		return m.waitOp(ctx, zone, op.Name)
	}
	resp.Body.Close()
	return nil
}

// List returns disks (all zones when zone is empty).
func (m *Manager) List(ctx context.Context, zone string) ([]disk.Disk, error) {
	if zone == "" {
		// aggregated list across zones
		path := fmt.Sprintf("/compute/v1/projects/%s/aggregated/disks", m.project)
		resp, err := m.do(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			err := m.decodeError(resp)
			return nil, err
		}
		var agg aggregatedResponse
		if err := json.NewDecoder(resp.Body).Decode(&agg); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()
		var out []disk.Disk
		for z, v := range agg.Items {
			// z like "zones/us-central1-a"
			zoneName := z
			if i := strings.LastIndex(zoneName, "/"); i >= 0 {
				zoneName = zoneName[i+1:]
			}
			for _, d := range v.Disks {
				out = append(out, toDisk(d, zoneName))
			}
		}
		sortDisks(out)
		return out, nil
	}
	if strings.TrimSpace(zone) == "" {
		return nil, disk.ErrInvalidDisk
	}
	path := fmt.Sprintf("/compute/v1/projects/%s/zones/%s/disks", m.project, zone)
	resp, err := m.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		err := m.decodeError(resp)
		return nil, err
	}
	var lr listResponse
	if err := json.NewDecoder(resp.Body).Decode(&lr); err != nil {
		resp.Body.Close()
		return nil, err
	}
	resp.Body.Close()
	out := make([]disk.Disk, 0, len(lr.Items))
	for _, d := range lr.Items {
		out = append(out, toDisk(d, zone))
	}
	sortDisks(out)
	return out, nil
}

// Resize grows a disk.
func (m *Manager) Resize(ctx context.Context, name, zone string, sizeGB int64) (disk.Disk, error) {
	if err := disk.ValidateResize(name, zone, sizeGB); err != nil {
		return disk.Disk{}, err
	}
	body := map[string]any{"sizeGb": strconv.FormatInt(sizeGB, 10)}
	path := fmt.Sprintf("/compute/v1/projects/%s/zones/%s/disks/%s/resize", m.project, zone, url.PathEscape(name))
	resp, err := m.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return disk.Disk{}, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return disk.Disk{}, disk.ErrNotFound
	}
	if resp.StatusCode == http.StatusConflict {
		resp.Body.Close()
		return disk.Disk{}, disk.ErrConflict
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		err := m.decodeError(resp)
		return disk.Disk{}, err
	}
	var op apiOperation
	if err := json.NewDecoder(resp.Body).Decode(&op); err == nil && op.Name != "" {
		resp.Body.Close()
		if err := m.waitOp(ctx, zone, op.Name); err != nil {
			return disk.Disk{}, err
		}
	} else {
		resp.Body.Close()
	}
	return m.Get(ctx, name, zone)
}

func sortDisks(out []disk.Disk) {
	// simple insertion sort by name
	for i := 1; i < len(out); i++ {
		j := i
		for j > 0 && out[j-1].Name > out[j].Name {
			out[j-1], out[j] = out[j], out[j-1]
			j--
		}
	}
}
