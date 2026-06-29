package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ansonjose97/tripgenie/internal/models"
)

type PackageRepository interface {
	GetAll(ctx context.Context) ([]models.Package, error)
	GetByID(ctx context.Context, id int) (*models.Package, error)
	Search(ctx context.Context, intent models.Intent) ([]models.Package, error)
	GetByIDs(ctx context.Context, ids []int) ([]models.Package, error)
	Count(ctx context.Context) (int, error)
}

type postgresPackageRepo struct {
	db *sql.DB
}

func NewPackageRepository(db *sql.DB) PackageRepository {
	return &postgresPackageRepo{db: db}
}

func (r *postgresPackageRepo) GetAll(ctx context.Context) ([]models.Package, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, destination, country, region, description,
		       price_eur, duration_days, departure_city, hotel_name,
		       hotel_stars, meal_plan, activities, tags, flight_direct,
		       available_from, available_to, image_url, created_at
		FROM packages ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("query packages: %w", err)
	}
	defer rows.Close()

	return scanPackages(rows)
}

func (r *postgresPackageRepo) GetByID(ctx context.Context, id int) (*models.Package, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, destination, country, region, description,
		       price_eur, duration_days, departure_city, hotel_name,
		       hotel_stars, meal_plan, activities, tags, flight_direct,
		       available_from, available_to, image_url, created_at
		FROM packages WHERE id = $1
	`, id)

	p, err := scanPackage(row)
	if err != nil {
		return nil, fmt.Errorf("get package %d: %w", id, err)
	}
	return p, nil
}

func (r *postgresPackageRepo) GetByIDs(ctx context.Context, ids []int) ([]models.Package, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id, name, destination, country, region, description,
		       price_eur, duration_days, departure_city, hotel_name,
		       hotel_stars, meal_plan, activities, tags, flight_direct,
		       available_from, available_to, image_url, created_at
		FROM packages WHERE id IN (%s) ORDER BY id
	`, strings.Join(placeholders, ","))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get packages by ids: %w", err)
	}
	defer rows.Close()

	return scanPackages(rows)
}

func (r *postgresPackageRepo) Search(ctx context.Context, intent models.Intent) ([]models.Package, error) {
	query := `
		SELECT id, name, destination, country, region, description,
		       price_eur, duration_days, departure_city, hotel_name,
		       hotel_stars, meal_plan, activities, tags, flight_direct,
		       available_from, available_to, image_url, created_at
		FROM packages WHERE 1=1
	`
	var args []interface{}
	argIdx := 1

	if intent.Budget > 0 {
		query += fmt.Sprintf(" AND price_eur <= $%d", argIdx)
		args = append(args, intent.Budget)
		argIdx++
	}

	if intent.DepartureCity != "" {
		query += fmt.Sprintf(" AND LOWER(departure_city) = LOWER($%d)", argIdx)
		args = append(args, intent.DepartureCity)
		argIdx++
	}

	if intent.DirectFlight {
		query += " AND flight_direct = true"
	}

	if intent.DurationDays > 0 {
		query += fmt.Sprintf(" AND duration_days <= $%d", argIdx)
		args = append(args, intent.DurationDays+2) // allow some flexibility
		argIdx++
	}

	if intent.Destination != "" {
		query += fmt.Sprintf(" AND (LOWER(destination) LIKE LOWER($%d) OR LOWER(country) LIKE LOWER($%d) OR LOWER(region) LIKE LOWER($%d))", argIdx, argIdx+1, argIdx+2)
		dest := "%" + intent.Destination + "%"
		args = append(args, dest, dest, dest)
		argIdx += 3
	}

	query += " ORDER BY price_eur ASC LIMIT 50"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search packages: %w", err)
	}
	defer rows.Close()

	return scanPackages(rows)
}

func (r *postgresPackageRepo) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM packages").Scan(&count)
	return count, err
}

func scanPackages(rows *sql.Rows) ([]models.Package, error) {
	var packages []models.Package
	for rows.Next() {
		var p models.Package
		var activitiesJSON, tagsJSON []byte

		err := rows.Scan(
			&p.ID, &p.Name, &p.Destination, &p.Country, &p.Region,
			&p.Description, &p.PriceEUR, &p.DurationDays, &p.DepartureCity,
			&p.HotelName, &p.HotelStars, &p.MealPlan, &activitiesJSON,
			&tagsJSON, &p.FlightDirect, &p.AvailableFrom, &p.AvailableTo,
			&p.ImageURL, &p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan package: %w", err)
		}

		json.Unmarshal(activitiesJSON, &p.Activities)
		json.Unmarshal(tagsJSON, &p.Tags)
		packages = append(packages, p)
	}
	return packages, rows.Err()
}

func scanPackage(row *sql.Row) (*models.Package, error) {
	var p models.Package
	var activitiesJSON, tagsJSON []byte

	err := row.Scan(
		&p.ID, &p.Name, &p.Destination, &p.Country, &p.Region,
		&p.Description, &p.PriceEUR, &p.DurationDays, &p.DepartureCity,
		&p.HotelName, &p.HotelStars, &p.MealPlan, &activitiesJSON,
		&tagsJSON, &p.FlightDirect, &p.AvailableFrom, &p.AvailableTo,
		&p.ImageURL, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	json.Unmarshal(activitiesJSON, &p.Activities)
	json.Unmarshal(tagsJSON, &p.Tags)
	return &p, nil
}
