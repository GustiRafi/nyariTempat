package model

// PaginationMeta contains pagination metadata
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// PlaceListResponse is the response for list places endpoint
type PlaceListResponse struct {
	Data []PlaceListItem `json:"data"`
	Meta PaginationMeta  `json:"meta"`
}

// PlaceDetailResponse is the response for place detail endpoint
type PlaceDetailResponse struct {
	Data          *Place        `json:"data"`
	NearbyPlaces  []NearbyPlace `json:"nearby_places"`
	RelatedPlaces []NearbyPlace `json:"related_places"`
}

// SearchResponse is the response for search endpoint
type SearchResponse struct {
	Data  []PlaceListItem `json:"data"`
	Meta  PaginationMeta  `json:"meta"`
	Query string          `json:"query,omitempty"`
}

// NearbyResponse is the response for nearby places endpoint
type NearbyResponse struct {
	Data      []NearbyPlace `json:"data"`
	Latitude  float64       `json:"latitude"`
	Longitude float64       `json:"longitude"`
	RadiusKm  int           `json:"radius_km"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
