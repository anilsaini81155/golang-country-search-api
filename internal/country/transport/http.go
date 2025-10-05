package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	countryendpoint "github.com/anilsaini81155/golang-country-search-api/internal/country/endpoint"
	"github.com/anilsaini81155/golang-country-search-api/internal/country/service"
	"github.com/anilsaini81155/golang-country-search-api/pkg/models"
	"github.com/go-kit/kit/endpoint"
	httptransport "github.com/go-kit/kit/transport/http"
)

type searchRequest struct {
	Name string `json:"name"`
}

type searchResponse struct {
	Country *models.CountryResponse `json:"country,omitempty"`
	Error   string                  `json:"error,omitempty"`
}

func makeSearchEndpoint(svc service.CountryService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(searchRequest)
		country, err := svc.GetCountry(ctx, req.Name)
		if err != nil {
			return searchResponse{Error: err.Error()}, nil
		}
		return searchResponse{Country: country}, nil
	}
}

func decodeSearchRequest(_ context.Context, r *http.Request) (interface{}, error) {
	name := r.URL.Query().Get("name")
	log.Println("Received name query param:", name)
	if name == "" {
		return nil, errors.New("missing 'name' query parameter")
	}
	return countryendpoint.SearchRequest{Name: name}, nil
}

func encodeResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	return json.NewEncoder(w).Encode(response)
}

func NewHTTPHandler(svc service.CountryService) http.Handler {
	ep := countryendpoint.MakeSearchEndpoint(svc)

	searchHandler := httptransport.NewServer(
		ep,
		decodeSearchRequest,
		encodeResponse,
	)

	mux := http.NewServeMux()
	mux.Handle("/api/countries/search", searchHandler)
	return mux
}
