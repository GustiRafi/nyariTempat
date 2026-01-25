package repository

import (
	"database/sql"
	"fmt"
	"nyariTempat/internal/model"
	"strings"
)

type PlaceRepository struct {
	DB *sql.DB
}

// GetAll returns paginated list of places
func (r *PlaceRepository) GetAll(page, limit int) ([]model.PlaceListItem, int64, error) {
	offset := (page - 1) * limit

	// Get total count
	var total int64
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM places WHERE is_published = true`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get places with primary image
	rows, err := r.DB.Query(`
		SELECT p.id, p.nama, p.slug, COALESCE(c.name, '') as category, p.province, 
			p.latitude, p.longitude, COALESCE(pi.image_url, '') as image_url
		FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN place_images pi ON p.id = pi.place_id AND pi.is_primary = true
		WHERE p.is_published = true
		ORDER BY p.id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var places []model.PlaceListItem
	for rows.Next() {
		var p model.PlaceListItem
		err := rows.Scan(&p.ID, &p.Nama, &p.Slug, &p.Category, &p.Province,
			&p.Latitude, &p.Longitude, &p.ImageURL)
		if err != nil {
			continue
		}
		places = append(places, p)
	}

	return places, total, nil
}

// Search places by query, category, and province
func (r *PlaceRepository) Search(query, category, province string, page, limit int) ([]model.PlaceListItem, int64, error) {
	offset := (page - 1) * limit

	// Build WHERE clause
	var conditions []string
	var args []interface{}
	argIdx := 1

	conditions = append(conditions, "p.is_published = true")

	if query != "" {
		conditions = append(conditions, fmt.Sprintf(
			"(LOWER(p.nama) LIKE $%d OR LOWER(p.description) LIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+strings.ToLower(query)+"%")
		argIdx++
	}

	if category != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(c.slug) = $%d", argIdx))
		args = append(args, strings.ToLower(category))
		argIdx++
	}

	if province != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(p.province) = $%d", argIdx))
		args = append(args, strings.ToLower(province))
		argIdx++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE %s
	`, whereClause)

	var total int64
	err := r.DB.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get places
	selectQuery := fmt.Sprintf(`
		SELECT p.id, p.nama, p.slug, COALESCE(c.name, '') as category, p.province,
			p.latitude, p.longitude, COALESCE(pi.image_url, '') as image_url
		FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN place_images pi ON p.id = pi.place_id AND pi.is_primary = true
		WHERE %s
		ORDER BY p.nama
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, limit, offset)

	rows, err := r.DB.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var places []model.PlaceListItem
	for rows.Next() {
		var p model.PlaceListItem
		err := rows.Scan(&p.ID, &p.Nama, &p.Slug, &p.Category, &p.Province,
			&p.Latitude, &p.Longitude, &p.ImageURL)
		if err != nil {
			continue
		}
		places = append(places, p)
	}

	return places, total, nil
}

// GetNearby returns places within radius (km) using Haversine formula
func (r *PlaceRepository) GetNearby(lat, long float64, radiusKm int, excludeID int64, limit int) ([]model.NearbyPlace, error) {
	// Haversine formula to calculate distance in km using subquery
	query := `
		SELECT * FROM (
			SELECT p.id, p.nama, p.slug, COALESCE(c.name, '') as category,
				COALESCE(pi.image_url, '') as image_url,
				p.latitude, p.longitude,
				(6371 * acos(
					LEAST(1.0, GREATEST(-1.0,
						cos(radians($1)) * cos(radians(p.latitude)) * 
						cos(radians(p.longitude) - radians($2)) + 
						sin(radians($1)) * sin(radians(p.latitude))
					))
				)) AS distance
			FROM places p
			LEFT JOIN categories c ON p.category_id = c.id
			LEFT JOIN place_images pi ON p.id = pi.place_id AND pi.is_primary = true
			WHERE p.is_published = true
				AND p.id != $3
				AND p.latitude IS NOT NULL 
				AND p.longitude IS NOT NULL
				AND p.latitude != 0
				AND p.longitude != 0
		) sub
		WHERE distance < $4
		ORDER BY distance
		LIMIT $5
	`

	rows, err := r.DB.Query(query, lat, long, excludeID, radiusKm, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []model.NearbyPlace
	for rows.Next() {
		var p model.NearbyPlace
		err := rows.Scan(&p.ID, &p.Nama, &p.Slug, &p.Category, &p.ImageURL,
			&p.Latitude, &p.Longitude, &p.Distance)
		if err != nil {
			continue
		}
		places = append(places, p)
	}

	return places, nil
}

// GetBySlug returns a place by its slug
func (r *PlaceRepository) GetBySlug(slug string) (*model.Place, error) {
	var p model.Place
	var categoryName sql.NullString

	err := r.DB.QueryRow(`
		SELECT p.id, p.nama, p.slug, p.category_id, COALESCE(c.name, '') as category_name,
			p.address, p.maps_embed, p.description, p.facilities, p.ticket_price,
			p.opening_hours, p.route, p.province, p.latitude, p.longitude,
			p.is_published, p.created_at, p.updated_at
		FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.slug = $1 AND p.is_published = true
	`, slug).Scan(
		&p.ID, &p.Nama, &p.Slug, &p.CategoryID, &categoryName,
		&p.Address, &p.MapsEmbed, &p.Description, &p.Facilities, &p.TicketPrice,
		&p.OpeningHours, &p.Route, &p.Province, &p.Latitude, &p.Longitude,
		&p.IsPublished, &p.CreatedAt, &p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Set category
	if categoryName.Valid {
		p.Category = &model.Category{Name: categoryName.String}
	}

	// Prepare JSON fields
	p.PrepareJSON()

	// Get images
	images, err := r.GetPlaceImages(p.ID)
	if err == nil {
		p.Images = images
	}

	return &p, nil
}

// GetPlaceImages returns all images for a place
func (r *PlaceRepository) GetPlaceImages(placeID int64) ([]model.PlaceImage, error) {
	rows, err := r.DB.Query(`
		SELECT id, place_id, image_url, is_primary, sort_order, created_at
		FROM place_images
		WHERE place_id = $1
		ORDER BY is_primary DESC, sort_order
	`, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []model.PlaceImage
	for rows.Next() {
		var img model.PlaceImage
		err := rows.Scan(&img.ID, &img.PlaceID, &img.ImageURL, &img.IsPrimary, &img.SortOrder, &img.CreatedAt)
		if err != nil {
			continue
		}
		images = append(images, img)
	}

	return images, nil
}

// GetByCategory returns places by category (excluding a specific place)
func (r *PlaceRepository) GetByCategory(categoryID int64, excludeID int64, limit int) ([]model.NearbyPlace, error) {
	rows, err := r.DB.Query(`
		SELECT p.id, p.nama, p.slug, COALESCE(c.name, '') as category,
			COALESCE(pi.image_url, '') as image_url,
			p.latitude, p.longitude
		FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN place_images pi ON p.id = pi.place_id AND pi.is_primary = true
		WHERE p.is_published = true
			AND p.category_id = $1
			AND p.id != $2
		ORDER BY RANDOM()
		LIMIT $3
	`, categoryID, excludeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []model.NearbyPlace
	for rows.Next() {
		var p model.NearbyPlace
		err := rows.Scan(&p.ID, &p.Nama, &p.Slug, &p.Category, &p.ImageURL,
			&p.Latitude, &p.Longitude)
		if err != nil {
			continue
		}
		places = append(places, p)
	}

	return places, nil
}

// GetPublished returns all published places (for backward compatibility)
func (r *PlaceRepository) GetPublished() ([]model.Place, error) {
	rows, err := r.DB.Query(`
		SELECT id, nama, COALESCE(c.name, '') as kategori, latitude, longitude, 
			COALESCE(facilities, ''), COALESCE(description, '')
		FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE is_published = true
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []model.Place
	for rows.Next() {
		var p model.Place
		var kategori, fasilitas, deskripsi string
		rows.Scan(&p.ID, &p.Nama, &kategori, &p.Latitude, &p.Longitude, &fasilitas, &deskripsi)
		p.Category = &model.Category{Name: kategori}
		p.FacilitiesStr = fasilitas
		p.DescriptionStr = deskripsi
		places = append(places, p)
	}

	return places, nil
}

// GetCategories returns all categories
func (r *PlaceRepository) GetCategories() ([]model.Category, error) {
	rows, err := r.DB.Query(`SELECT id, name, slug FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []model.Category
	for rows.Next() {
		var c model.Category
		rows.Scan(&c.ID, &c.Name, &c.Slug)
		categories = append(categories, c)
	}

	return categories, nil
}

// ===== ADMIN CRUD METHODS =====

// GetByID returns a place by ID (for admin, includes unpublished)
func (r *PlaceRepository) GetByID(id int64) (*model.Place, error) {
	var p model.Place
	var categoryName sql.NullString

	err := r.DB.QueryRow(`
		SELECT p.id, p.nama, p.slug, p.category_id, COALESCE(c.name, '') as category_name,
			p.address, p.maps_embed, p.description, p.facilities, p.ticket_price,
			p.opening_hours, p.route, p.province, p.latitude, p.longitude,
			p.is_published, p.created_at, p.updated_at
		FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1
	`, id).Scan(
		&p.ID, &p.Nama, &p.Slug, &p.CategoryID, &categoryName,
		&p.Address, &p.MapsEmbed, &p.Description, &p.Facilities, &p.TicketPrice,
		&p.OpeningHours, &p.Route, &p.Province, &p.Latitude, &p.Longitude,
		&p.IsPublished, &p.CreatedAt, &p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if categoryName.Valid {
		p.Category = &model.Category{Name: categoryName.String}
	}

	p.PrepareJSON()

	images, err := r.GetPlaceImages(p.ID)
	if err == nil {
		p.Images = images
	}

	return &p, nil
}

// GetAllAdmin returns paginated list of all places (including unpublished)
func (r *PlaceRepository) GetAllAdmin(page, limit int) ([]model.PlaceListItem, int64, error) {
	offset := (page - 1) * limit

	var total int64
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM places`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.DB.Query(`
		SELECT p.id, p.nama, p.slug, COALESCE(c.name, '') as category, p.province, 
			p.latitude, p.longitude, COALESCE(pi.image_url, '') as image_url
		FROM places p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN place_images pi ON p.id = pi.place_id AND pi.is_primary = true
		ORDER BY p.id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var places []model.PlaceListItem
	for rows.Next() {
		var p model.PlaceListItem
		err := rows.Scan(&p.ID, &p.Nama, &p.Slug, &p.Category, &p.Province,
			&p.Latitude, &p.Longitude, &p.ImageURL)
		if err != nil {
			continue
		}
		places = append(places, p)
	}

	return places, total, nil
}

// Create inserts a new place
func (r *PlaceRepository) Create(req *model.CreatePlaceRequest) (*model.Place, error) {
	slug := generateSlug(req.Nama)

	var id int64
	err := r.DB.QueryRow(`
		INSERT INTO places (nama, slug, category_id, address, maps_embed, description, 
			facilities, ticket_price, opening_hours, route, province, latitude, longitude, 
			is_published, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW(), NOW())
		RETURNING id
	`, req.Nama, slug, req.CategoryID, req.Address, req.MapsEmbed, req.Description,
		req.Facilities, req.TicketPrice, req.OpeningHours, req.Route, req.Province,
		req.Latitude, req.Longitude, req.IsPublished).Scan(&id)

	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

// Update updates a place
func (r *PlaceRepository) Update(id int64, req *model.UpdatePlaceRequest) (*model.Place, error) {
	place, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}
	if place == nil {
		return nil, fmt.Errorf("place not found")
	}

	// Update only provided fields
	nama := place.Nama
	if req.Nama != "" {
		nama = req.Nama
	}
	slug := place.Slug
	if req.Nama != "" {
		slug = generateSlug(req.Nama)
	}
	categoryID := place.CategoryID
	if req.CategoryID != 0 {
		categoryID = req.CategoryID
	}
	address := place.AddressStr
	if req.Address != "" {
		address = req.Address
	}
	mapsEmbed := place.MapsEmbedStr
	if req.MapsEmbed != "" {
		mapsEmbed = req.MapsEmbed
	}
	description := place.DescriptionStr
	if req.Description != "" {
		description = req.Description
	}
	facilities := place.FacilitiesStr
	if req.Facilities != "" {
		facilities = req.Facilities
	}
	ticketPrice := place.TicketPriceStr
	if req.TicketPrice != "" {
		ticketPrice = req.TicketPrice
	}
	openingHours := place.OpeningHoursStr
	if req.OpeningHours != "" {
		openingHours = req.OpeningHours
	}
	route := place.RouteStr
	if req.Route != "" {
		route = req.Route
	}
	province := place.Province
	if req.Province != "" {
		province = req.Province
	}
	latitude := place.Latitude
	if req.Latitude != 0 {
		latitude = req.Latitude
	}
	longitude := place.Longitude
	if req.Longitude != 0 {
		longitude = req.Longitude
	}
	isPublished := place.IsPublished
	if req.IsPublished != nil {
		isPublished = *req.IsPublished
	}

	_, err = r.DB.Exec(`
		UPDATE places SET 
			nama = $1, slug = $2, category_id = $3, address = $4, maps_embed = $5,
			description = $6, facilities = $7, ticket_price = $8, opening_hours = $9,
			route = $10, province = $11, latitude = $12, longitude = $13, 
			is_published = $14, updated_at = NOW()
		WHERE id = $15
	`, nama, slug, categoryID, address, mapsEmbed, description, facilities,
		ticketPrice, openingHours, route, province, latitude, longitude, isPublished, id)

	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

// Delete removes a place by ID
func (r *PlaceRepository) Delete(id int64) error {
	// First delete related images
	_, err := r.DB.Exec(`DELETE FROM place_images WHERE place_id = $1`, id)
	if err != nil {
		return err
	}

	// Then delete the place
	result, err := r.DB.Exec(`DELETE FROM places WHERE id = $1`, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("place not found")
	}

	return nil
}

// generateSlug creates a URL-friendly slug from a name
func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove special characters
	var result strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}
