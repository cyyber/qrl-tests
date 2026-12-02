// Package graphql queries the GraphQL API of an execution client.
package graphql

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 45 * time.Second}

// Query runs query and returns its data. It returns an error if the response
// has any GraphQL errors, even if it also has data.
func Query(ctx context.Context, url, query string) (map[string]any, error) {
	data, err := post(ctx, url, query)
	if err != nil {
		return nil, fmt.Errorf("%w (query %.200s)", err, strings.Join(strings.Fields(query), " "))
	}
	return data, nil
}

func post(ctx context.Context, url, query string) (map[string]any, error) {
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var result struct {
		Data   map[string]any `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	// gqrl answers a request it rejects in plain text, or with an empty body
	// if it doesn't serve GraphQL.
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("%s: %.200q", response.Status, bytes.TrimSpace(raw))
	}

	if len(result.Errors) > 0 {
		messages := make([]string, len(result.Errors))
		for i, queryErr := range result.Errors {
			messages[i] = queryErr.Message
		}
		return nil, errors.New(strings.Join(messages, "; "))
	}

	if result.Data == nil {
		return nil, fmt.Errorf("%s: no data", response.Status)
	}
	return result.Data, nil
}
