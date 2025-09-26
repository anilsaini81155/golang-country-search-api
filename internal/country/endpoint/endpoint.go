package endpoint

import (
	"context"

	"github.com/anilsaini81155/golang-country-search-api/internal/country/service"
	"github.com/anilsaini81155/golang-country-search-api/pkg/models"
	"github.com/go-kit/kit/endpoint"
)

type SearchRequest struct {
	Name string `json:"name"`
}

type SearchResponse struct {
	Country *models.CountryResponse `json:"country,omitempty"`
	Error   string                  `json:"error,omitempty"`
}

// MakeSearchEndpoint returns an endpoint wrapping the service's GetCountry method.
func MakeSearchEndpoint(svc service.CountryService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req, ok := request.(SearchRequest)
		if !ok {
			return SearchResponse{Error: "invalid request"}, nil
		}

		country, err := svc.GetCountry(ctx, req.Name)
		if err != nil {
			return SearchResponse{Error: err.Error()}, nil
		}

		return SearchResponse{Country: country}, nil
	}
}
