package server

type Header struct {
	Code int    `json:"code"` // 状态码 0为成功
	Err  string `json:"err"`  // 错误信息
	Msg  string `json:"msg"`  // info内容
}

type PaasApplications struct {
	Header Header            `json:"header"`
	Apps   []PaasApplication `json:"apps,omitempty"`
}

type PaasApplication struct {
	ID         int               `json:"id"`
	Name       string            `json:"name"`
	Labels     map[string]string `json:"labels,omitempty"`
	AliasName  string            `json:"aliasName"`
	PaasTenant PaasTenant        `json:",inline"`
}

type PaasTenant struct {
	TenantID        int      `json:"tenantID"`
	Tenant          string   `json:"tenant"`
	TenantAliasName string   `json:"tenantAliasName"`
	Email           []string `json:"email"`
}
type ClusterListItem struct {
	ClusterCode  string `json:"clusterCode"`
	ClusterName  string `json:"clusterName"`
	ClusterLevel string `json:"clusterLevel"`
	ClusterDesc  string `json:"clusterDesc"`
	NetSegment   string `json:"netSegment"`
	Version      string `json:"version"`
}

type ClusterListResponse struct {
	Code int               `json:"code"`
	Data []ClusterListItem `json:"data"`
}
