package goelasticsearchv8

import (
	"context"
	"io"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/stretchr/testify/require"
)

func TestCat_Elasticsearch(t *testing.T) {
	wantBody := `[
  {
    "health" : "yellow",
    "status" : "open",
    "index" : "movies",
    "uuid" : "MfYHN88DSmWdJ6PS3K-gwg",
    "pri" : "1",
    "rep" : "1",
    "docs.count" : "3",
    "docs.deleted" : "3",
    "store.size" : "28.2kb",
    "pri.store.size" : "28.2kb",
    "dataset.size" : "28.2kb"
  }
]
`
	es, err := elasticsearch.NewClient(elasticsearchConfig)
	require.NoError(t, err)

	req := esapi.CatIndicesRequest{
		Format: "json",
		Pretty: true,
	}
	ctx := context.Background()
	res, err := req.Do(ctx, es)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, 200, res.StatusCode)

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, wantBody, string(body))
}

func TestCat_OpenSearch(t *testing.T) {
	wantErr := "the client noticed that the server is not Elasticsearch and we do not support this unknown product"

	es, err := elasticsearch.NewClient(openSearchConfig)
	t.Log(err)
	require.NoError(t, err)

	req := esapi.CatIndicesRequest{
		Format: "json",
		Pretty: true,
	}
	ctx := context.Background()
	res, err := req.Do(ctx, es)
	require.EqualError(t, err, wantErr)
	require.Nil(t, res)
}
