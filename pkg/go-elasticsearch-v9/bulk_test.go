package goelasticsearchv9

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/stretchr/testify/require"
)

var (
	indexName = "movies"
	docs      = []struct {
		ID    string
		Title string
		Year  int
	}{
		{"1", "The Dark Knight", 2008},
		{"2", "Inception", 2010},
		{"3", "Interstellar", 2014},
	}
)

func bulkBody() io.ReadSeeker {
	bulkBody := &bytes.Buffer{}
	for i, doc := range docs {
		fmt.Fprintf(bulkBody, `{"index":{"_index":"%s","_id":"%d"}}`+"\n", indexName, i+1)
		data, _ := json.Marshal(doc)
		bulkBody.Write(data)
		bulkBody.WriteByte('\n')
	}
	return strings.NewReader(bulkBody.String())
}

func TestBulk_FluentBit(t *testing.T) {
	wantErr := "the client noticed that the server is not Elasticsearch and we do not support this unknown product"

	es, err := elasticsearch.NewClient(fluentBitCfg)
	require.NoError(t, err)
	require.NotNil(t, es)

	res, err := es.Info()
	require.EqualError(t, err, wantErr)
	require.Nil(t, res)
}

func TestBulk_Elasticsearch(t *testing.T) {
	es, err := elasticsearch.NewClient(elasticsearchConfig)
	require.NoError(t, err)

	body := bulkBody()
	res, err := es.Bulk(body, es.Bulk.WithIndex(indexName))
	require.NoError(t, err)
	require.Equal(t, 400, res.StatusCode)
	require.True(t, res.IsError())
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, "", string(resBody))
}

func TestBulk_OpenSearch(t *testing.T) {
	wantErr := "the client noticed that the server is not Elasticsearch and we do not support this unknown product"

	es, err := elasticsearch.NewClient(openSearchConfig)
	require.NoError(t, err)
	require.NotNil(t, es)

	res, err := es.Info()
	require.EqualError(t, err, wantErr)
	require.Nil(t, res)
}
