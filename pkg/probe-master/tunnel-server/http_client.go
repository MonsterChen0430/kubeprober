package server

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
)

func NewHTTPClient(cfg *Config) *HTTPClient {
	return &HTTPClient{
		cfg: cfg,
	}
}

type HTTPClient struct {
	cfg *Config
}

func (c *HTTPClient) Send(request *http.Request, encodeParam bool) ([]byte, error) {
	cfg := c.cfg
	if encodeParam {
		param := map[string]string{}
		addSignInfoToParam(param, cfg.Secret, cfg.AppKey)
		q := request.URL.Query()
		for k, v := range param {
			q.Add(k, v)
		}
		request.URL.RawQuery = q.Encode()
	}
	client := http.Client{Timeout: cfg.HttpTimeout}
	resp, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	code := resp.StatusCode
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if code/100 != 2 {
		return nil, fmt.Errorf("code(%d) is not 2XX, body: %s", code, string(b))
	}
	return b, err
}

func (c *HTTPClient) SendPlain(originReq *http.Request, proxy bool, cluster string) ([]byte, error) {
	var request *http.Request
	var err error
	cfg := c.cfg
	if proxy {
		request, err = c.wrapProxyRequest(originReq, cluster)
		if err != nil {
			return nil, err
		}
	} else {
		request = originReq
	}
	client := http.Client{Timeout: cfg.HttpTimeout}
	resp, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	code := resp.StatusCode
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if code/100 != 2 {
		return nil, fmt.Errorf("code(%d) is not 2XX, body: %s", code, string(b))
	}
	return b, err
}

func (c *HTTPClient) wrapProxyRequest(originReq *http.Request, cluster string) (*http.Request, error) {
	originReq.URL.RawQuery = originReq.URL.Query().Encode()
	src := originReq.URL.String()
	cfg := c.cfg
	param := make(map[string]string)
	param["paasBasicClusterCode"] = cluster
	addSignInfoToParam(param, cfg.Secret, cfg.AppKey)
	req, err := http.NewRequest(originReq.Method, cfg.ProxyChannelUrl, originReq.Body)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	for k, v := range param {
		q.Add(k, v)
	}
	req.URL.RawQuery = q.Encode()

	for k, v := range originReq.Header {
		for _, vv := range v {
			req.Header.Add(k, vv)
		}
	}
	req.Header.Add("Request-Url", src)
	return req, nil
}

func addSignInfoToParam(param map[string]string, secret, appKey string) {
	param["v"] = "1.0"
	param["sign_method"] = "md5"
	param["app_key"] = appKey

	keys := make([]string, 0, len(param))
	for k := range param {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sign := secret
	for _, k := range keys {
		if k == "sign" || param[k] == "" {
			continue
		}
		sign += k
		sign += param[k]
	}
	sign += secret
	hash := md5.Sum([]byte(sign))
	param["sign"] = strings.ToUpper(hex.EncodeToString(hash[:]))
}
