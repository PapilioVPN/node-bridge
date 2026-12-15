package bridge

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/PapilioVPN/node-bridge/internal/grpcapi/nodev1"
)

type MaintKind string

const (
	UpdateGeodata MaintKind = "geodata"
	UpdateXray    MaintKind = "xray"
	UpgradeNode   MaintKind = "node"
)

type MaintState string

const (
	MaintQueued      MaintState = "queued"
	MaintRunning     MaintState = "running"
	MaintSucceeded   MaintState = "succeeded"
	MaintFailed      MaintState = "failed"
	MaintInterrupted MaintState = "interrupted"
)

type MaintRequest struct {
	ID      string    `json:"id"`
	Kind    MaintKind `json:"kind"`
	GeoIP   string    `json:"geoip,omitempty"`
	GeoSite string    `json:"geosite,omitempty"`
	Binary  string    `json:"binary,omitempty"`
	Bundle  string    `json:"bundle,omitempty"`
	Version string    `json:"version,omitempty"`
}

var maintVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)

func (r MaintRequest) Validate() error {
	if !maintenanceID(r.ID) {
		return errors.New("maintenance ID must be 32 lowercase hexadecimal characters")
	}
	switch r.Kind {
	case UpdateGeodata:
		if maintHex(r.GeoIP, 64) && maintHex(r.GeoSite, 64) && r.Binary == "" && r.Bundle == "" && r.Version == "" {
			return nil
		}
	case UpdateXray:
		if r.GeoIP == "" && r.GeoSite == "" && maintHex(r.Binary, 64) && r.Bundle == "" && r.Version == "" {
			return nil
		}
	case UpgradeNode:
		if r.GeoIP == "" && r.GeoSite == "" && r.Binary == "" && maintHex(r.Bundle, 64) &&
			len(r.Version) <= 48 && maintVersion.MatchString(r.Version) {
			return nil
		}
	}
	return errors.New("invalid maintenance inputs for the selected operation")
}

type MaintResult struct {
	NodeVersion string            `json:"node_version,omitempty"`
	CoreVersion string            `json:"core_version,omitempty"`
	SHA256      map[string]string `json:"sha256,omitempty"`
}

type MaintOperation struct {
	Request MaintRequest `json:"request"`
	State   MaintState   `json:"state"`
	Result  *MaintResult `json:"result,omitempty"`
	Error   string       `json:"error,omitempty"`
}

var maintKinds = map[MaintKind]nodev1.MaintKind{
	UpdateGeodata: nodev1.MaintKind_MAINT_KIND_GEODATA,
	UpdateXray:    nodev1.MaintKind_MAINT_KIND_XRAY,
	UpgradeNode:   nodev1.MaintKind_MAINT_KIND_NODE,
}

var maintStates = map[nodev1.MaintState]MaintState{
	nodev1.MaintState_MAINT_STATE_QUEUED:      MaintQueued,
	nodev1.MaintState_MAINT_STATE_RUNNING:     MaintRunning,
	nodev1.MaintState_MAINT_STATE_SUCCEEDED:   MaintSucceeded,
	nodev1.MaintState_MAINT_STATE_FAILED:      MaintFailed,
	nodev1.MaintState_MAINT_STATE_INTERRUPTED: MaintInterrupted,
}

// StartMaintenance accepts an operation ID and never replaces an existing request under that ID.
func (c *Client) StartMaintenance(ctx context.Context, req MaintRequest) (MaintOperation, error) {
	if err := req.Validate(); err != nil {
		return MaintOperation{}, err
	}
	if c.maint != nil {
		response, err := c.maint.Start(ctx, &nodev1.MaintRequest{
			Id: req.ID, Kind: maintKinds[req.Kind], Geoip: req.GeoIP, Geosite: req.GeoSite,
			Binary: req.Binary, Bundle: req.Bundle, Version: req.Version,
		})
		if err != nil {
			return MaintOperation{}, err
		}
		return decodeMaint(response)
	}
	data, err := json.Marshal(req)
	if err != nil {
		return MaintOperation{}, err
	}
	var op MaintOperation
	err = c.request(ctx, http.MethodPost, "/v1/maintenance", bytes.NewReader(data), &op, false)
	return op, err
}

// Maintenance reads the durable outcome by ID.
func (c *Client) Maintenance(ctx context.Context, id string) (MaintOperation, error) {
	if !maintenanceID(id) {
		return MaintOperation{}, errors.New("maintenance ID must be 32 lowercase hexadecimal characters")
	}
	if c.maint != nil {
		response, err := c.maint.Get(ctx, &nodev1.MaintID{Id: id})
		if err != nil {
			return MaintOperation{}, err
		}
		return decodeMaint(response)
	}
	var op MaintOperation
	err := c.read(ctx, "/v1/maintenance/"+id, &op, false)
	return op, err
}

func maintenanceID(id string) bool {
	return maintHex(id, 32)
}

func maintHex(id string, size int) bool {
	if len(id) != size || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func decodeMaint(value *nodev1.MaintOperation) (MaintOperation, error) {
	req := value.GetRequest()
	state := maintStates[value.GetState()]
	var kind MaintKind
	for name, wire := range maintKinds {
		if req.GetKind() == wire {
			kind = name
			break
		}
	}
	if state == "" || kind == "" || !maintenanceID(req.GetId()) {
		return MaintOperation{}, errors.New("invalid maintenance response")
	}
	op := MaintOperation{
		Request: MaintRequest{
			ID: req.GetId(), Kind: kind, GeoIP: req.GetGeoip(), GeoSite: req.GetGeosite(),
			Binary: req.GetBinary(), Bundle: req.GetBundle(), Version: req.GetVersion(),
		},
		State: state, Error: value.GetError(),
	}
	if result := value.GetResult(); result != nil {
		op.Result = &MaintResult{
			NodeVersion: result.GetNodeVersion(), CoreVersion: result.GetCoreVersion(), SHA256: result.GetSha256(),
		}
	}
	return op, nil
}
