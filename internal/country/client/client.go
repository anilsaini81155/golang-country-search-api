package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/anilsaini81155/golang-country-search-api/pkg/models"
)

type CountryAPIClient interface {
	FetchCountry(ctx context.Context, name string) (*models.CountryResponse, error)
}

type restCountryClient struct {
	baseURL string
	client  *http.Client
}

func NewRestCountryClient() CountryAPIClient {
	return &restCountryClient{
		baseURL: "https://restcountries.com/v3.1/name/",
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (rc *restCountryClient) FetchCountry(ctx context.Context, name string) (*models.CountryResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rc.baseURL+name, nil)
	if err != nil {
		return nil, err
	}

	resp, err := rc.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed with status: %s", resp.Status)
	}

	var result []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("country not found")
	}

	country := &models.CountryResponse{
		Name:       result[0]["name"].(map[string]interface{})["common"].(string),
		Capital:    result[0]["capital"].([]interface{})[0].(string),
		Currency:   extractCurrencySymbol(result[0]["currencies"]),
		Population: int64(result[0]["population"].(float64)),
	}

	return country, nil
}

func extractCurrencySymbol(data interface{}) string {
	if currencies, ok := data.(map[string]interface{}); ok {
		for _, v := range currencies {
			if val, ok := v.(map[string]interface{}); ok {
				return val["symbol"].(string)
			}
		}
	}
	return ""
}
