package service

import (
	"context"

	"github.com/anilsaini81155/golang-country-search-api/internal/country/cache"
	"github.com/anilsaini81155/golang-country-search-api/internal/country/client"
	"github.com/anilsaini81155/golang-country-search-api/pkg/models"
)

type CountryService interface {
	GetCountry(ctx context.Context, name string) (*models.CountryResponse, error)
}

type countryService struct {
	cache  cache.Cache
	client client.CountryAPIClient
}

func NewCountryService(c cache.Cache, cl client.CountryAPIClient) CountryService {
	return &countryService{
		cache:  c,
		client: cl,
	}
}

func (s *countryService) GetCountry(ctx context.Context, name string) (*models.CountryResponse, error) {
	if val, ok := s.cache.Get(name); ok {
		return val.(*models.CountryResponse), nil
	}

	country, err := s.client.FetchCountry(ctx, name)
	if err != nil {
		return nil, err
	}

	s.cache.Set(name, country)
	return country, nil
}
