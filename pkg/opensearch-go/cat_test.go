package opensearchgo

import (
	"context"
	"io"
	"net/http"
	"testing"

	"k8s.io/utils/ptr"

	"github.com/opensearch-project/opensearch-go/v4"
	"github.com/opensearch-project/opensearch-go/v4/opensearchapi"
	"github.com/stretchr/testify/require"
)

func TestCat_Elasticsearch(t *testing.T) {
	wantIndices := []opensearchapi.CatIndexResp{
		{
			Health:           "yellow",
			Status:           "open",
			Index:            "movies",
			UUID:             "hJQtYdu9Rj-R1xOqaKAE_g",
			Primary:          ptr.To(1),
			Replica:          ptr.To(1),
			DocsCount:        ptr.To(3),
			DocDeleted:       ptr.To(3),
			StoreSize:        ptr.To("13kb"),
			PrimaryStoreSize: ptr.To("13kb"),
		}}
	wantResponse := &opensearch.Response{
		StatusCode: 200,
		Header:     http.Header{"Content-Type": []string{"application/json"}, "X-Elastic-Product": []string{"Elasticsearch"}},
		Body:       io.NopCloser(nil),
	}

	cli, err := newClient(elasticsearchConfig)
	require.NoError(t, err)

	req := &opensearchapi.CatIndicesReq{}
	res, err := cli.Cat.Indices(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, wantIndices, res.Indices)

	response := res.Inspect().Response
	wantResponse.Body = response.Body
	require.Equal(t, wantResponse, res.Inspect().Response)
}

func TestCat_OpenSearch(t *testing.T) {
	wantIndices := []opensearchapi.CatIndexResp{
		{
			Health:           "green",
			Status:           "open",
			Index:            ".plugins-ml-config",
			UUID:             "bbha0zpUS9-7VDUwK7_QaQ",
			Primary:          ptr.To(1),
			Replica:          ptr.To(0),
			DocsCount:        ptr.To(1),
			DocDeleted:       ptr.To(0),
			StoreSize:        ptr.To("4kb"),
			PrimaryStoreSize: ptr.To("4kb"),
		},
		{
			Health:           "green",
			Status:           "open",
			Index:            ".opendistro_security",
			UUID:             "dK8Ct59ET2WSIfSMN-XAXw",
			Primary:          ptr.To(1),
			Replica:          ptr.To(0),
			DocsCount:        ptr.To(9),
			DocDeleted:       ptr.To(0),
			StoreSize:        ptr.To("80.7kb"),
			PrimaryStoreSize: ptr.To("80.7kb"),
		},
	}

	cli, err := newClient(openSearchConfig)
	require.NoError(t, err)

	req := &opensearchapi.CatIndicesReq{}
	res, err := cli.Cat.Indices(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, wantIndices, res.Indices)
}
