package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/PapilioVPN/node-bridge/internal/grpcapi/nodev1"
)

type GeoIPRequest struct {
	Interfaces []string `json:"interfaces"`
	SHA256     string   `json:"sha256"`
	Group      string   `json:"group"`
}

type GeoIPPolicy struct {
	Interface string `json:"interface"`
	Active    bool   `json:"active"`
	Group     string `json:"group,omitempty"`
	SHA256    string `json:"sha256,omitempty"`
	IPv4      int    `json:"ipv4_prefixes"`
	IPv6      int    `json:"ipv6_prefixes"`
}

// GeoIPBlock replaces the destination policy on all selected tunnel interfaces.
func (c *Client) GeoIPBlock(ctx context.Context, req GeoIPRequest) ([]GeoIPPolicy, error) {
	if c.geoIP != nil {
		return decodeGeoIP(c.geoIP.Block(ctx, &nodev1.GeoIPBlockRequest{
			Interfaces: req.Interfaces, Sha256: req.SHA256, Group: req.Group,
		}))
	}
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var result []GeoIPPolicy
	err = c.request(ctx, http.MethodPut, "/v1/host/geoip", bytes.NewReader(data), &result, false)
	return result, err
}

// GeoIPStatus reads the current kernel policy on the selected interfaces.
func (c *Client) GeoIPStatus(ctx context.Context, interfaces ...string) ([]GeoIPPolicy, error) {
	if c.geoIP != nil {
		return decodeGeoIP(c.geoIP.Status(ctx, &nodev1.GeoIPInterfaces{Interfaces: interfaces}))
	}
	var result []GeoIPPolicy
	err := c.request(ctx, http.MethodGet, geoIPPath(interfaces), nil, &result, false)
	return result, err
}

// GeoIPClear removes the policy from all selected tunnel interfaces.
func (c *Client) GeoIPClear(ctx context.Context, interfaces ...string) ([]GeoIPPolicy, error) {
	if c.geoIP != nil {
		return decodeGeoIP(c.geoIP.Clear(ctx, &nodev1.GeoIPInterfaces{Interfaces: interfaces}))
	}
	var result []GeoIPPolicy
	err := c.request(ctx, http.MethodDelete, geoIPPath(interfaces), nil, &result, false)
	return result, err
}

func geoIPPath(interfaces []string) string {
	query := url.Values{"interface": interfaces}
	return "/v1/host/geoip?" + query.Encode()
}

func decodeGeoIP(value *nodev1.GeoIPResponse, err error) ([]GeoIPPolicy, error) {
	if err != nil {
		return nil, err
	}
	result := make([]GeoIPPolicy, 0, len(value.Policies))
	for _, policy := range value.Policies {
		result = append(result, GeoIPPolicy{
			Interface: policy.Interface, Active: policy.Active, Group: policy.Group, SHA256: policy.Sha256,
			IPv4: int(policy.Ipv4Prefixes), IPv6: int(policy.Ipv6Prefixes),
		})
	}
	return result, nil
}
