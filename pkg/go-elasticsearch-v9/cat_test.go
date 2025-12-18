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
	wantBody := "[ ]\n"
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
	wantBody := "[ ]\n"
	es, err := elasticsearch.NewClient(openSearchConfig)
	t.Log(err)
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
