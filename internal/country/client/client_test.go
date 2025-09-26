package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchCountry_Success(t *testing.T) {
	// Mock REST Countries API
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := []map[string]interface{}{
			{
				"name":       map[string]interface{}{"common": "Testland"},
				"capital":    []interface{}{"Test City"},
				"population": float64(12345),
				"currencies": map[string]interface{}{
					"TST": map[string]interface{}{"symbol": "T"},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	// Create a client that points to this test server
	rc := &restCountryClient{
		baseURL: server.URL + "/", // note slash so name is appended cleanly
		client: &http.Client{
			Timeout: 2 * time.Second,
		},
	}

	ctx := context.Background()
	country, err := rc.FetchCountry(ctx, "whatever")
	require.NoError(t, err)
	require.NotNil(t, country)

	assert.Equal(t, "Testland", country.Name)
	assert.Equal(t, "Test City", country.Capital)
	assert.Equal(t, "T", country.Currency)
	assert.Equal(t, int64(12345), country.Population)
}

func TestFetchCountry_Non200(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("bad request"))
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	rc := &restCountryClient{
		baseURL: server.URL + "/",
		client: &http.Client{
			Timeout: 2 * time.Second,
		},
	}

	ctx := context.Background()
	country, err := rc.FetchCountry(ctx, "anything")
	assert.Error(t, err)
	assert.Nil(t, country)
}

func TestFetchCountry_InvalidJSON(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{ invalid json }`))
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	rc := &restCountryClient{
		baseURL: server.URL + "/",
		client: &http.Client{
			Timeout: 2 * time.Second,
		},
	}

	ctx := context.Background()
	country, err := rc.FetchCountry(ctx, "bad")
	assert.Error(t, err)
	assert.Nil(t, country)
}
