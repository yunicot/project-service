package project

import (
	"fmt"
	"strings"

	"github.com/yunicot/project-service/internal/domain/entity"
	"github.com/yunicot/project-service/pkg/ptr"
)

const (
	brandLaba  = "laba"
	brandSkvot = "skvot"
	brandRobot = "r_d"

	brandUnknown = "unknown"
)

var brandMap = map[string]entity.Brand{
	brandLaba:  entity.BrandLaba,
	brandSkvot: entity.BrandSkvot,
	brandRobot: entity.BrandRobot,
}

var brandMapReverse = map[entity.Brand]string{
	entity.BrandLaba:  brandLaba,
	entity.BrandSkvot: brandSkvot,
	entity.BrandRobot: brandRobot,
}

func parseBrand(v *string) (*entity.Brand, error) {
	if v == nil {
		return nil, nil
	}

	brand := strings.TrimSpace(*v)
	if b, ok := brandMap[brand]; ok {
		return &b, nil
	}
	return nil, fmt.Errorf("invalid brand: %s", brand)
}

func formatBrand(brand *entity.Brand) *string {
	if brand == nil {
		return nil
	}

	if s, ok := brandMapReverse[*brand]; ok {
		return &s
	}

	return ptr.Of(brandUnknown)
}
