package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anilsaini81155/golang-country-search-api/pkg/models"
	"github.com/stretchr/testify/assert"
)

// A dummy service for testing

type dummyService struct {
	resp *models.CountryResponse
	err  error
}

func (d *dummyService) GetCountry(_ context.Context, name string) (*models.CountryResponse, error) {
	if d.err != nil {
		return nil, d.err
	}
	return d.resp, nil
}

func TestHTTPHandler_Success(t *testing.T) {
	svc := &dummyService{resp: &models.CountryResponse{
		Name:       "Test",
		Capital:    "Cap",
		Currency:   "Cur",
		Population: 999,
	}}
	handler := NewHTTPHandler(svc)

	// Create test server
	ts := httptest.NewServer(handler)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/countries/search?name=Test")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Country *models.CountryResponse `json:"country,omitempty"`
		Error   string                  `json:"error,omitempty"`
	}
	err = json.NewDecoder(resp.Body).Decode(&body)
	assert.NoError(t, err)
	assert.Nil(t, body.Error)
	assert.NotNil(t, body.Country)
	assert.Equal(t, "Test", body.Country.Name)
}

func TestHTTPHandler_Error(t *testing.T) {
	svc := &dummyService{resp: nil, err: errors.New("fail")}
	handler := NewHTTPHandler(svc)

	ts := httptest.NewServer(handler)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/countries/search?name=Foo")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Country *models.CountryResponse `json:"country,omitempty"`
		Error   string                  `json:"error,omitempty"`
	}
	err = json.NewDecoder(resp.Body).Decode(&body)
	assert.NoError(t, err)
	assert.NotNil(t, body.Error)
	assert.Nil(t, body.Country)
}
