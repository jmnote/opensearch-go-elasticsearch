package opensearchgo

import (
	"crypto/tls"
	"net/http"

	"github.com/opensearch-project/opensearch-go/v4"
	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
)

var (
	elasticsearchConfig = opensearch.Config{
		Addresses: []string{"https://localhost:9200"},
		Username:  "elastic",
		Password:  "changeme",
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	openSearchConfig = opensearch.Config{
		Addresses: []string{"https://localhost:9201"},
		Username:  "admin",
		Password:  "strong-P@ssw0rd",
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	fluentBitCfg = opensearch.Config{
		Addresses: []string{"http://localhost:9202"},
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
)

func newClient(clientConfig opensearch.Config) (*opensearchapi.Client, error) {
	cfg := opensearchapi.Config{
		Client: clientConfig,
	}
	return opensearchapi.NewClient(cfg)
}
