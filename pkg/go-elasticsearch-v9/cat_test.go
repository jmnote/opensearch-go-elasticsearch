package goelasticsearchv9

import (
	"context"
	"io"
	"testing"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/esapi"
	"github.com/stretchr/testify/require"
)

func TestCat_Elasticsearch(t *testing.T) {
	wantBody := `[
  {
    "health" : "yellow",
    "status" : "open",
    "index" : "movies",
    "uuid" : "hJQtYdu9Rj-R1xOqaKAE_g",
    "pri" : "1",
    "rep" : "1",
    "docs.count" : "3",
    "docs.deleted" : "3",
    "store.size" : "13kb",
    "pri.store.size" : "13kb",
    "dataset.size" : "13kb"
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
