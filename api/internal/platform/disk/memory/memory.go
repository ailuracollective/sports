// Package memory provides an in-memory disk.Manager for tests.
//
// A Manager records disks instead of contacting a provider, so tests assert on
// what a caller built without a network or GCP. It is safe for concurrent use.
package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/disk"
)

// Manager is an in-memory disk.Manager for tests.
type Manager struct {
	mu    sync.Mutex
	disks map[string]disk.Disk // key: zone/name
	fail  error
	now   func() time.Time
}

// New returns an empty in-memory manager.
func New() *Manager {
	return &Manager{disks: map[string]disk.Disk{}, now: time.Now}
}

// FailWith makes every later operation return err. A nil err restores normal
// behaviour.
func (m *Manager) FailWith(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fail = err
}

// Create validates req and records the disk.
func (m *Manager) Create(ctx context.Context, req disk.CreateRequest) (disk.Disk, error) {
	if err := disk.ValidateCreateRequest(req); err != nil {
		return disk.Disk{}, err
	}
	if err := ctx.Err(); err != nil {
		return disk.Disk{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return disk.Disk{}, m.fail
	}
	key := req.Zone + "/" + req.Name
	if _, ok := m.disks[key]; ok {
		return disk.Disk{}, disk.ErrAlreadyExists
	}
	d := disk.Disk{
		Name:      req.Name,
		Zone:      req.Zone,
		SizeGB:    req.SizeGB,
		Type:      req.Type,
		Status:    disk.DiskStatusReady,
		Labels:    cloneLabels(req.Labels),
		CreatedAt: m.now().UTC(),
	}
	m.disks[key] = d
	return d, nil
}

// Get returns the disk or ErrNotFound.
func (m *Manager) Get(ctx context.Context, name, zone string) (disk.Disk, error) {
	if err := disk.ValidateCreateRequest(disk.CreateRequest{Name: name, Zone: zone, SizeGB: disk.MinDiskSizeGB, Type: disk.DiskTypeStandard}); err != nil {
		return disk.Disk{}, err
	}
	if err := ctx.Err(); err != nil {
		return disk.Disk{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return disk.Disk{}, m.fail
	}
	d, ok := m.disks[zone+"/"+name]
	if !ok {
		return disk.Disk{}, disk.ErrNotFound
	}
	return d, nil
}

// Delete removes the disk or returns ErrNotFound.
func (m *Manager) Delete(ctx context.Context, name, zone string) error {
	if err := disk.ValidateCreateRequest(disk.CreateRequest{Name: name, Zone: zone, SizeGB: disk.MinDiskSizeGB, Type: disk.DiskTypeStandard}); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return m.fail
	}
	key := zone + "/" + name
	if _, ok := m.disks[key]; !ok {
		return disk.ErrNotFound
	}
	delete(m.disks, key)
	return nil
}

// List returns disks in zone (all zones when zone is empty), sorted by name.
func (m *Manager) List(ctx context.Context, zone string) ([]disk.Disk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return nil, m.fail
	}
	out := []disk.Disk{}
	for _, d := range m.disks {
		if zone == "" || d.Zone == zone {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Resize grows the disk or returns ErrConflict when not READY.
func (m *Manager) Resize(ctx context.Context, name, zone string, sizeGB int64) (disk.Disk, error) {
	if err := disk.ValidateResize(name, zone, sizeGB); err != nil {
		return disk.Disk{}, err
	}
	if err := ctx.Err(); err != nil {
		return disk.Disk{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return disk.Disk{}, m.fail
	}
	key := zone + "/" + name
	d, ok := m.disks[key]
	if !ok {
		return disk.Disk{}, disk.ErrNotFound
	}
	if d.Status != disk.DiskStatusReady {
		return disk.Disk{}, disk.ErrConflict
	}
	if sizeGB < d.SizeGB {
		return disk.Disk{}, disk.ErrConflict
	}
	d.SizeGB = sizeGB
	m.disks[key] = d
	return d, nil
}

func cloneLabels(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
