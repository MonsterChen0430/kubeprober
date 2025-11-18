package server

import (
	"encoding/json"
	"errors"
	"net/http"
)

const (
	RouteApplicationTenant = "/app-manager/app/brief"
	RouteClusterList       = "/basicapp/cluster"
)

func NewPaasPlatformClient(cfg *Config, cli *HTTPClient) *PaasPlatformClient {
	return &PaasPlatformClient{
		PaasUrl: cfg.PaasHost,
		Client:  cli,
	}
}

type PaasPlatformClient struct {
	PaasUrl string
	Client  *HTTPClient
}

func (c *PaasPlatformClient) GetPaasAppAndTenant() (*PaasApplications, error) {
	req, err := http.NewRequest(http.MethodGet, c.PaasUrl+RouteApplicationTenant, nil)
	if err != nil {
		return nil, err
	}
	r, err := c.Client.Send(req, true)
	if err != nil {
		return nil, err
	}
	var ret PaasApplications
	if err := json.Unmarshal(r, &ret); err != nil {
		return nil, err
	}
	if ret.Header.Code == -1 {
		return nil, errors.New(ret.Header.Msg)
	}
	return &ret, nil
}

func (c *PaasPlatformClient) GetClustersList() ([]ClusterListItem, error) {
	req, err := http.NewRequest(http.MethodGet, c.PaasUrl+RouteClusterList, nil)
	if err != nil {
		return nil, err
	}
	r, err := c.Client.Send(req, true)
	if err != nil {
		return nil, err
	}
	var ret ClusterListResponse
	if err := json.Unmarshal(r, &ret); err != nil {
		return nil, err
	}
	if ret.Code != 0 {
		return nil, errors.New("fail: " + string(r))
	}
	return ret.Data, nil
}

func (c *PaasPlatformClient) GetClustersCodeList() ([]string, error) {
	var clusters []string
	data, err := c.GetClustersList()
	if err != nil {
		return clusters, err
	}
	for _, datum := range data {
		clusters = append(clusters, datum.ClusterCode)
	}
	return clusters, nil
}
