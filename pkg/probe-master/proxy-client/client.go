// Copyright (c) 2021 Terminus, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// See the License for the specific language governing permissions and
// limitations under the License.

package proxyclient

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
)

// ProxyConfig 代理服务配置
type ProxyConfig struct {
	ProxyHost  string        // 代理服务 host，如：paas.myhexin.com
	AppKey     string        // app_key
	AppSecret  string        // app_secret
	SignMethod string        // "md5"
	Version    string        // "1.0"
	Timeout    time.Duration // 请求超时时间
}

// ClusterInfo 集群信息（从 /basicapp/cluster 接口获取）
type ClusterInfo struct {
	ClusterCode  string `json:"clusterCode"`
	ClusterName  string `json:"clusterName"`
	ClusterLevel string `json:"clusterLevel"`
	ClusterDesc  string `json:"clusterDesc"`
	// ... 其他字段根据需要添加
}

// ClusterListResponse 集群列表响应
type ClusterListResponse struct {
	Code int           `json:"code"`
	Data []ClusterInfo `json:"data"`
	Msg  string        `json:"msg"`
}

// GetClusterList 获取集群列表
func GetClusterList(config *ProxyConfig) ([]ClusterInfo, error) {
	// 构建请求 URL: http://{proxyHost}/basicapp/cluster
	reqURL := fmt.Sprintf("http://%s/basicapp/cluster", config.ProxyHost)

	// 构建签名参数
	params := map[string]string{
		"app_key":     config.AppKey,
		"sign_method": config.SignMethod,
		"v":           config.Version,
	}

	// 计算签名
	sign := generateSign(params, config.AppSecret)
	params["sign"] = sign

	// 构建完整 URL
	u, err := url.Parse(reqURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	// 发送请求
	client := &http.Client{Timeout: config.Timeout}
	resp, err := client.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster list: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var clusterResp ClusterListResponse
	if err := json.Unmarshal(body, &clusterResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if clusterResp.Code != 0 {
		return nil, fmt.Errorf("api returned error: code=%d, msg=%s", clusterResp.Code, clusterResp.Msg)
	}

	return clusterResp.Data, nil
}

// generateSign 生成签名
func generateSign(params map[string]string, secret string) string {
	// 1. 排除 sign 参数，按 ASCII 排序
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// 2. 拼接参数
	var buf strings.Builder
	for _, k := range keys {
		buf.WriteString(k)
		buf.WriteString(params[k])
	}
	paramStr := buf.String()

	// 3. 前后加上 secret，MD5 加密
	signStr := secret + paramStr + secret
	hash := md5.Sum([]byte(signStr))

	// 4. 转大写返回
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// GetProbeReportFromAgent 通过代理服务从 Agent 获取 ProbeReport
func GetProbeReportFromAgent(config *ProxyConfig, clusterCode, reportName, reportNamespace string) (*kubeproberv1.ProbeReport, error) {
	// 1. 构建代理请求 URL
	proxyURL := fmt.Sprintf("http://%s/basicapp/api/v1/proxy", config.ProxyHost)
	u, err := url.Parse(proxyURL)
	if err != nil {
		return nil, err
	}

	// 2. 构建签名参数
	params := map[string]string{
		"paasBasicClusterCode": clusterCode,
		"app_key":              config.AppKey,
		"sign_method":          config.SignMethod,
		"v":                    config.Version,
	}
	sign := generateSign(params, config.AppSecret)
	params["sign"] = sign

	// 3. 设置查询参数
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	// 4. 构建 Agent 接口路径
	agentPath := fmt.Sprintf("/probe-report?name=%s&namespace=%s",
		url.QueryEscape(reportName), url.QueryEscape(reportNamespace))

	// 5. 创建请求
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	// 6. 设置 Request-Url header（指向 Agent 的接口）
	req.Header.Set("Request-Url", agentPath)

	// 7. 发送请求
	client := &http.Client{Timeout: config.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to request agent: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // ProbeReport 不存在
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	// 8. 解析响应
	var report kubeproberv1.ProbeReport
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &report, nil
}

// CreateProxyConfig 从配置创建 ProxyConfig
func CreateProxyConfig(proxyHost, appKey, appSecret, signMethod, version string, timeout time.Duration) *ProxyConfig {
	if signMethod == "" {
		signMethod = "md5"
	}
	if version == "" {
		version = "1.0"
	}
	if timeout == 0 {
		timeout = 5 * time.Minute
	}

	return &ProxyConfig{
		ProxyHost:  proxyHost,
		AppKey:     appKey,
		AppSecret:  appSecret,
		SignMethod: signMethod,
		Version:    version,
		Timeout:    timeout,
	}
}

// DeleteProbeReportFromAgent 通过代理服务从 Agent 删除 ProbeReport
func DeleteProbeReportFromAgent(config *ProxyConfig, clusterCode, reportName, reportNamespace string) error {
	return deleteResourceFromAgent(config, clusterCode, "/probe-report", reportName, reportNamespace)
}

// CreateProbeInAgent 通过代理服务在 Agent 创建 Probe
func CreateProbeInAgent(config *ProxyConfig, clusterCode string, probe *kubeproberv1.Probe, namespace string) error {
	// 1. 构建代理请求 URL
	proxyURL := fmt.Sprintf("http://%s/basicapp/api/v1/proxy", config.ProxyHost)
	u, err := url.Parse(proxyURL)
	if err != nil {
		return err
	}

	// 2. 构建签名参数
	params := map[string]string{
		"paasBasicClusterCode": clusterCode,
		"app_key":              config.AppKey,
		"sign_method":          config.SignMethod,
		"v":                    config.Version,
		"namespace":            namespace,
	}
	sign := generateSign(params, config.AppSecret)
	params["sign"] = sign

	// 3. 设置查询参数
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	// 4. 构建 Agent 接口路径
	agentPath := fmt.Sprintf("/probe?namespace=%s", url.QueryEscape(namespace))

	// 5. 序列化 Probe
	body, err := json.Marshal(probe)
	if err != nil {
		return fmt.Errorf("failed to marshal Probe: %w", err)
	}

	// 6. 创建请求
	req, err := http.NewRequest("POST", u.String(), strings.NewReader(string(body)))
	if err != nil {
		return err
	}

	// 7. 设置 Request-Url header 和 Content-Type
	req.Header.Set("Request-Url", agentPath)
	req.Header.Set("Content-Type", "application/json")

	// 8. 发送请求
	client := &http.Client{Timeout: config.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to request agent: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusConflict {
		return nil // 已存在，不算错误
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteProbeFromAgent 通过代理服务从 Agent 删除 Probe
func DeleteProbeFromAgent(config *ProxyConfig, clusterCode, probeName, namespace string) error {
	return deleteResourceFromAgent(config, clusterCode, "/probe", probeName, namespace)
}

// deleteResourceFromAgent 通用的删除资源函数
func deleteResourceFromAgent(config *ProxyConfig, clusterCode, resourcePath, name, namespace string) error {
	// 1. 构建代理请求 URL
	proxyURL := fmt.Sprintf("http://%s/basicapp/api/v1/proxy", config.ProxyHost)
	u, err := url.Parse(proxyURL)
	if err != nil {
		return err
	}

	// 2. 构建签名参数
	params := map[string]string{
		"paasBasicClusterCode": clusterCode,
		"app_key":              config.AppKey,
		"sign_method":          config.SignMethod,
		"v":                    config.Version,
	}
	sign := generateSign(params, config.AppSecret)
	params["sign"] = sign

	// 3. 设置查询参数
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	// 4. 构建 Agent 接口路径
	agentPath := fmt.Sprintf("%s?name=%s&namespace=%s",
		resourcePath, url.QueryEscape(name), url.QueryEscape(namespace))

	// 5. 创建请求
	req, err := http.NewRequest("DELETE", u.String(), nil)
	if err != nil {
		return err
	}

	// 6. 设置 Request-Url header
	req.Header.Set("Request-Url", agentPath)

	// 7. 发送请求
	client := &http.Client{Timeout: config.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to request agent: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil // 不存在，不算错误
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// CreateProbeReportInAgent 通过代理服务在 Agent 创建 ProbeReport
func CreateProbeReportInAgent(config *ProxyConfig, clusterCode string, report *kubeproberv1.ProbeReport) error {
	// 1. 构建代理请求 URL
	proxyURL := fmt.Sprintf("http://%s/basicapp/api/v1/proxy", config.ProxyHost)
	u, err := url.Parse(proxyURL)
	if err != nil {
		return err
	}

	// 2. 构建签名参数
	params := map[string]string{
		"paasBasicClusterCode": clusterCode,
		"app_key":              config.AppKey,
		"sign_method":          config.SignMethod,
		"v":                    config.Version,
		"namespace":            report.Namespace,
	}
	sign := generateSign(params, config.AppSecret)
	params["sign"] = sign

	// 3. 设置查询参数
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	// 4. 构建 Agent 接口路径
	agentPath := fmt.Sprintf("/probe-report?namespace=%s", url.QueryEscape(report.Namespace))

	// 5. 序列化 ProbeReport
	body, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("failed to marshal ProbeReport: %w", err)
	}

	// 6. 创建请求
	req, err := http.NewRequest("POST", u.String(), strings.NewReader(string(body)))
	if err != nil {
		return err
	}

	// 7. 设置 Request-Url header 和 Content-Type
	req.Header.Set("Request-Url", agentPath)
	req.Header.Set("Content-Type", "application/json")

	// 8. 发送请求
	client := &http.Client{Timeout: config.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to request agent: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusConflict {
		return nil // 已存在，不算错误
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}
