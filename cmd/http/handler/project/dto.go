package project

import (
	"fmt"

	"github.com/yunicot/project-service/internal/app/project"
	"github.com/yunicot/project-service/internal/domain/entity"
)

type Project struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Domain        string   `json:"domain"`
	Brand         *string  `json:"brand"`
	Title         string   `json:"title"`
	Active        bool     `json:"active"`
	DefaultLocale string   `json:"default_locale"`
	Locales       []string `json:"locales"`
}

func CreateResponse(p entity.Project) Project {
	return Project{
		ID:            p.ID.String(),
		Name:          p.Name,
		Domain:        p.Domain,
		Brand:         formatBrand(p.Brand),
		Title:         p.Title,
		Active:        p.Active,
		DefaultLocale: p.DefaultLocale,
		Locales:       p.Locales,
	}
}

type ListResponse struct {
	Items []Project `json:"items"`
}

type CreateRequest struct {
	Name          string   `json:"name"`
	Domain        string   `json:"domain"`
	Brand         string   `json:"brand"`
	Title         string   `json:"title"`
	Active        bool     `json:"active"`
	DefaultLocale string   `json:"default_locale"`
	Locales       []string `json:"locales"`
}

func (r CreateRequest) ToInput() (*project.CreateInput, error) {
	brand, err := parseBrand(&r.Brand)
	if err != nil {
		return nil, fmt.Errorf("create brand: %w", err)
	}

	return &project.CreateInput{
		Name:          r.Name,
		Domain:        r.Domain,
		Brand:         brand,
		Title:         r.Title,
		Active:        r.Active,
		DefaultLocale: r.DefaultLocale,
		Locales:       r.Locales,
	}, nil
}

type PatchRequest struct {
	Name          *string  `json:"name"`
	Domain        *string  `json:"domain"`
	Brand         *string  `json:"brand"`
	Title         *string  `json:"title"`
	Active        *bool    `json:"active"`
	DefaultLocale *string  `json:"default_locale"`
	Locales       []string `json:"locales"`
}

func (r PatchRequest) ToInput() (*project.UpdateInput, error) {
	brand, err := parseBrand(r.Brand)
	if err != nil {
		return nil, fmt.Errorf("create brand: %w", err)
	}

	return &project.UpdateInput{
		Name:          r.Name,
		Domain:        r.Domain,
		Brand:         brand,
		Title:         r.Title,
		Active:        r.Active,
		DefaultLocale: r.DefaultLocale,
		Locales:       r.Locales,
	}, nil
}
