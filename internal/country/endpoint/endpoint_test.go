package endpoint

import (
	"context"
	"errors"
	"testing"

	"github.com/anilsaini81155/golang-country-search-api/pkg/models"
	"github.com/stretchr/testify/assert"
)

// Mock service

type mockSvc struct {
	resp *models.CountryResponse
	err  error
}

func (m *mockSvc) GetCountry(ctx context.Context, name string) (*models.CountryResponse, error) {
	return m.resp, m.err
}

func TestMakeSearchEndpoint_Success(t *testing.T) {
	expected := &models.CountryResponse{Name: "A", Capital: "B", Currency: "C", Population: 100}
	svc := &mockSvc{resp: expected, err: nil}
	ep := MakeSearchEndpoint(svc)

	resp, err := ep(context.Background(), SearchRequest{Name: "A"})
	assert.NoError(t, err)

	sr, ok := resp.(SearchResponse)
	assert.True(t, ok)
	assert.Nil(t, sr.Error)
	assert.Equal(t, expected, sr.Country)
}

func TestMakeSearchEndpoint_Error(t *testing.T) {
	svc := &mockSvc{resp: nil, err: errors.New("something wrong")}
	ep := MakeSearchEndpoint(svc)

	resp, err := ep(context.Background(), SearchRequest{Name: "X"})
	assert.NoError(t, err)

	sr, ok := resp.(SearchResponse)
	assert.True(t, ok)
	assert.NotNil(t, sr.Error)
	assert.Empty(t, sr.Country)
}
