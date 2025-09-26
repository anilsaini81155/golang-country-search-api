package service

import (
	"context"
	"errors"
	"testing"

	"github.com/anilsaini81155/golang-country-search-api/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Manual mocks

type mockCache struct {
	store map[string]interface{}
}

func (m *mockCache) Get(key string) (interface{}, bool) {
	val, ok := m.store[key]
	return val, ok
}

func (m *mockCache) Set(key string, value interface{}) {
	m.store[key] = value
}

type mockClient struct {
	resp *models.CountryResponse
	err  error
}

func (m *mockClient) FetchCountry(ctx context.Context, name string) (*models.CountryResponse, error) {
	return m.resp, m.err
}

func TestGetCountry_FromCache(t *testing.T) {
	mc := &mockCache{store: map[string]interface{}{
		"X": &models.CountryResponse{Name: "X", Capital: "C", Currency: "Y", Population: 1},
	}}
	cli := &mockClient{}

	svc := NewCountryService(mc, cli)

	ctx := context.Background()
	country, err := svc.GetCountry(ctx, "X")
	require.NoError(t, err)
	require.NotNil(t, country)
	assert.Equal(t, "X", country.Name)

	// client should not be invoked (mockClient returns nil resp by default)
}

func TestGetCountry_FromAPI(t *testing.T) {
	mc := &mockCache{store: map[string]interface{}{}}
	expected := &models.CountryResponse{Name: "Z", Capital: "Cap", Currency: "Cur", Population: 42}
	cli := &mockClient{resp: expected, err: nil}

	svc := NewCountryService(mc, cli)
	ctx := context.Background()
	got, err := svc.GetCountry(ctx, "Z")
	require.NoError(t, err)
	require.Equal(t, expected, got)

	// Now it should be stored in cache
	v2, ok := mc.Get("Z")
	assert.True(t, ok)
	assert.Equal(t, expected, v2)
}

func TestGetCountry_APIError(t *testing.T) {
	mc := &mockCache{store: map[string]interface{}{}}
	cli := &mockClient{resp: nil, err: errors.New("api failed")}

	svc := NewCountryService(mc, cli)
	ctx := context.Background()
	got, err := svc.GetCountry(ctx, "Any")
	assert.Error(t, err)
	assert.Nil(t, got)
}
