package opensearchgo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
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
	want := &opensearchapi.BulkResp{
		Took:   0,
		Errors: false,
		Items: []map[string]opensearchapi.BulkRespItem{
			{"index": {Status: 201, Result: "created"}},
			{"index": {Status: 201, Result: "created"}},
			{"index": {Status: 201, Result: "created"}},
		},
	}
	cli, err := newClient(fluentBitCfg)
	require.NoError(t, err)

	ctx := context.Background()
	res, err := cli.Bulk(ctx, opensearchapi.BulkReq{Body: bulkBody()})
	require.NoError(t, err)
	require.Equal(t, want.Took, res.Took)
	require.Equal(t, want.Errors, res.Errors)
	require.Equal(t, want.Items, res.Items)
}

func TestBulk_Elasticsearch(t *testing.T) {
	want := &opensearchapi.BulkResp{
		Took:   200,
		Errors: false,
		Items: []map[string]opensearchapi.BulkRespItem{
			{"index": {Index: "movies", ID: "1", Version: 1, Type: "", Result: "created", SeqNo: 0, PrimaryTerm: 1, Status: 201}},
			{"index": {Index: "movies", ID: "2", Version: 1, Type: "", Result: "created", PrimaryTerm: 1, Status: 201}},
			{"index": {Index: "movies", ID: "3", Version: 1, Type: "", Result: "created", SeqNo: 2, PrimaryTerm: 1, Status: 201}},
		},
	}

	cli, err := newClient(elasticsearchConfig)
	require.NoError(t, err)

	ctx := context.Background()
	res, err := cli.Bulk(ctx, opensearchapi.BulkReq{Body: bulkBody()})
	require.NoError(t, err)
	want.Took = res.Took
	require.Equal(t, want.Errors, res.Errors)
	require.Equal(t, len(want.Items), len(res.Items))
}

func TestBulk_OpenSearch(t *testing.T) {
	want := &opensearchapi.BulkResp{
		Took:   200,
		Errors: false,
		Items: []map[string]opensearchapi.BulkRespItem{
			{"index": {Index: "movies", ID: "1", Version: 1, Type: "", Result: "created", SeqNo: 0, PrimaryTerm: 1, Status: 201}},
			{"index": {Index: "movies", ID: "2", Version: 1, Type: "", Result: "created", PrimaryTerm: 1, Status: 201}},
			{"index": {Index: "movies", ID: "3", Version: 1, Type: "", Result: "created", SeqNo: 2, PrimaryTerm: 1, Status: 201}},
		},
	}

	cli, err := newClient(openSearchConfig)
	require.NoError(t, err)

	ctx := context.Background()
	res, err := cli.Bulk(ctx, opensearchapi.BulkReq{Body: bulkBody()})
	require.NoError(t, err)
	want.Took = res.Took
	require.Equal(t, want.Errors, res.Errors)
	require.Equal(t, len(want.Items), len(res.Items))
}
