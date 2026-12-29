// Package previewmealpackages implements preview meal packages.
package previewmealpackages

import (
	"context"

	"example.com/hotel-twin/app"
	meal "example.com/hotel-twin/services/meal-package-engine/client"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Brand  string `json:"-" path:"brand"`
	PlanID string `json:"planId" query:"planId"`
}
type Output = meal.Result

func Validate(_ Input) error                   { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Ask(ctx context.Context, services app.Services, input Input) (Output, error) {
	if services.MealPackageEngine == nil {
		return Output{}, platform.ErrUnavailable
	}
	res, err := services.MealPackageEngine.PreviewMealPackages(ctx, meal.PreviewMealPackagesParams{Tenant: input.Brand, PlanId: input.PlanID})
	if err != nil {
		return Output{}, err
	}
	result, ok := res.(*meal.Result)
	if !ok {
		return Output{}, platform.ErrUnavailable
	}
	return *result, nil
}
