package graphql

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testQuery = "{ block { number } }"

func serve(t *testing.T, query string, status int, body string) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, "application/json", request.Header.Get("Content-Type"))
		var payload map[string]string
		assert.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
		assert.Equal(t, map[string]string{"query": query}, payload)

		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server.URL
}

func TestQuery(t *testing.T) {
	for _, test := range []struct {
		name    string
		status  int
		body    string
		want    map[string]any
		wantErr string // without the query
	}{
		{
			name:   "data",
			status: http.StatusOK,
			body:   `{"data":{"block":{"number":"0x5"}}}`,
			want:   map[string]any{"block": map[string]any{"number": "0x5"}},
		},
		{
			name:    "a GraphQL error",
			status:  http.StatusBadRequest,
			body:    `{"errors":[{"message":"Cannot query field \"nope\" on type \"Block\".","locations":[{"line":1,"column":11}]}]}`,
			wantErr: `Cannot query field "nope" on type "Block".`,
		},
		{
			name:    "several GraphQL errors",
			status:  http.StatusBadRequest,
			body:    `{"errors":[{"message":"first"},{"message":"second"}]}`,
			wantErr: "first; second",
		},
		{
			name:    "a GraphQL error alongside partial data",
			status:  http.StatusBadRequest,
			body:    `{"errors":[{"message":"block not found","path":["block"]}],"data":{"block":null}}`,
			wantErr: "block not found",
		},
		{
			name:    "a timed out query, which gqrl answers with 200 OK",
			status:  http.StatusOK,
			body:    `{"errors":[{"message":"request timed out"}]}`,
			wantErr: "request timed out",
		},
		{
			name:    "a malformed request",
			status:  http.StatusBadRequest,
			body:    "unexpected content after JSON value\n",
			wantErr: `400 Bad Request: "unexpected content after JSON value"`,
		},
		{
			name:    "a node without GraphQL",
			status:  http.StatusNotFound,
			body:    "",
			wantErr: `404 Not Found: ""`,
		},
		{
			name:    "a long response body",
			status:  http.StatusBadRequest,
			body:    strings.Repeat("é", 300),
			wantErr: `400 Bad Request: "` + strings.Repeat("é", 200) + `"`,
		},
		{
			name:    "a response without data",
			status:  http.StatusOK,
			body:    `{}`,
			wantErr: "200 OK: no data",
		},
		{
			name:    "a response that is not JSON",
			status:  http.StatusOK,
			body:    "<html>",
			wantErr: `200 OK: "<html>"`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			url := serve(t, testQuery, test.status, test.body)

			data, err := Query(t.Context(), url, testQuery)

			if test.wantErr != "" {
				require.EqualError(t, err, test.wantErr+" (query "+testQuery+")")
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, data)
		})
	}
}

func TestQueryLongQuery(t *testing.T) {
	query := "{\n  block {\n    number\n  }\n}" + strings.Repeat(" # padding", 50)
	url := serve(t, query, http.StatusBadRequest, `{"errors":[{"message":"failed"}]}`)

	_, err := Query(t.Context(), url, query)

	oneLine := "{ block { number } }" + strings.Repeat(" # padding", 50)
	require.EqualError(t, err, "failed (query "+oneLine[:200]+")")
}

func TestQueryNetworkError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Length", "100")
		_, _ = writer.Write([]byte(`{"data":`))
		assert.NoError(t, http.NewResponseController(writer).Flush())
		panic(http.ErrAbortHandler)
	}))
	t.Cleanup(server.Close)

	_, err := Query(t.Context(), server.URL, testQuery)

	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.ErrorContains(t, err, "(query "+testQuery+")")

	server.Close()

	_, err = Query(t.Context(), server.URL, testQuery)

	require.ErrorContains(t, err, "connection refused")
	require.ErrorContains(t, err, "(query "+testQuery+")")
}

func TestQueryCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := Query(ctx, "http://127.0.0.1:0", testQuery)

	require.ErrorIs(t, err, context.Canceled)
}
