package service

import (
	"nyariTempat/internal/model"
	"nyariTempat/internal/repository"
)

type PlaceService struct {
	Repo *repository.PlaceRepository
}

// GetPlaces returns paginated list of places
func (s *PlaceService) GetPlaces(page, limit int) (*model.PlaceListResponse, error) {
	// Validate pagination params
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	places, total, err := s.Repo.GetAll(page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &model.PlaceListResponse{
		Data: places,
		Meta: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// SearchPlaces searches places by query, category, and province
func (s *PlaceService) SearchPlaces(query, category, province string, page, limit int) (*model.SearchResponse, error) {
	// Validate pagination params
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	places, total, err := s.Repo.Search(query, category, province, page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &model.SearchResponse{
		Data:  places,
		Query: query,
		Meta: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetNearbyPlaces returns places within radius from given coordinates
func (s *PlaceService) GetNearbyPlaces(lat, long float64, radiusKm int) (*model.NearbyResponse, error) {
	// Validate radius
	if radiusKm < 1 {
		radiusKm = 10
	}
	if radiusKm > 100 {
		radiusKm = 100
	}

	places, err := s.Repo.GetNearby(lat, long, radiusKm, 0, 20)
	if err != nil {
		return nil, err
	}

	return &model.NearbyResponse{
		Data:      places,
		Latitude:  lat,
		Longitude: long,
		RadiusKm:  radiusKm,
	}, nil
}

// GetPlaceDetail returns place detail with nearby and related places
func (s *PlaceService) GetPlaceDetail(slug string) (*model.PlaceDetailResponse, error) {
	place, err := s.Repo.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	if place == nil {
		return nil, nil
	}

	// Get nearby places (within 15km)
	nearbyPlaces, _ := s.Repo.GetNearby(place.Latitude, place.Longitude, 15, place.ID, 5)

	// Get related places (same category)
	var relatedPlaces []model.NearbyPlace
	if place.CategoryID > 0 {
		relatedPlaces, _ = s.Repo.GetByCategory(place.CategoryID, place.ID, 5)
	}

	return &model.PlaceDetailResponse{
		Data:          place,
		NearbyPlaces:  nearbyPlaces,
		RelatedPlaces: relatedPlaces,
	}, nil
}

// GetCategories returns all categories
func (s *PlaceService) GetCategories() ([]model.Category, error) {
	return s.Repo.GetCategories()
}

// ListPlaces returns all places (for backward compatibility)
func (s *PlaceService) ListPlaces() ([]model.Place, error) {
	return s.Repo.GetPublished()
}

// ===== ADMIN CRUD METHODS =====

// GetAllPlacesAdmin returns paginated list of all places (including unpublished)
func (s *PlaceService) GetAllPlacesAdmin(page, limit int) (*model.PlaceListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	places, total, err := s.Repo.GetAllAdmin(page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &model.PlaceListResponse{
		Data: places,
		Meta: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetPlaceByIDAdmin returns a place by ID (for admin)
func (s *PlaceService) GetPlaceByIDAdmin(id int64) (*model.Place, error) {
	return s.Repo.GetByID(id)
}

// CreatePlace creates a new place
func (s *PlaceService) CreatePlace(req *model.CreatePlaceRequest) (*model.Place, error) {
	return s.Repo.Create(req)
}

// UpdatePlace updates a place
func (s *PlaceService) UpdatePlace(id int64, req *model.UpdatePlaceRequest) (*model.Place, error) {
	return s.Repo.Update(id, req)
}

// DeletePlace deletes a place
func (s *PlaceService) DeletePlace(id int64) error {
	return s.Repo.Delete(id)
}
