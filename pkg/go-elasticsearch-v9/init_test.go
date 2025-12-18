package goelasticsearchv9

import (
	"crypto/tls"
	"net/http"

	"github.com/elastic/go-elasticsearch/v9"
)

var (
	elasticsearchConfig = elasticsearch.Config{
		Addresses: []string{"https://localhost:9200"},
		Username:  "elastic",
		Password:  "changeme",
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	openSearchConfig = elasticsearch.Config{
		Addresses: []string{"https://localhost:9201"},
		Username:  "admin",
		Password:  "strong-P@ssw0rd",
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	fluentBitCfg = elasticsearch.Config{
		Addresses: []string{"http://localhost:9202"},
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
		CACert:    nil,
	}
)
