package model

import (
	"database/sql"
	"time"
)

type Place struct {
	ID              int64          `json:"id"`
	Nama            string         `json:"nama"`
	Slug            string         `json:"slug"`
	CategoryID      int64          `json:"category_id"`
	Category        *Category      `json:"category,omitempty"`
	Address         sql.NullString `json:"-"`
	AddressStr      string         `json:"address,omitempty"`
	MapsEmbed       sql.NullString `json:"-"`
	MapsEmbedStr    string         `json:"maps_embed,omitempty"`
	Description     sql.NullString `json:"-"`
	DescriptionStr  string         `json:"description,omitempty"`
	Facilities      sql.NullString `json:"-"`
	FacilitiesStr   string         `json:"facilities,omitempty"`
	TicketPrice     sql.NullString `json:"-"`
	TicketPriceStr  string         `json:"ticket_price,omitempty"`
	OpeningHours    sql.NullString `json:"-"`
	OpeningHoursStr string         `json:"opening_hours,omitempty"`
	Route           sql.NullString `json:"-"`
	RouteStr        string         `json:"route,omitempty"`
	Province        string         `json:"province"`
	Latitude        float64        `json:"latitude"`
	Longitude       float64        `json:"longitude"`
	IsPublished     bool           `json:"is_published"`
	CreatedAt       time.Time      `json:"created_at,omitempty"`
	UpdatedAt       time.Time      `json:"updated_at,omitempty"`
	Images          []PlaceImage   `json:"images,omitempty"`
	Distance        float64        `json:"distance,omitempty"` // For nearby places (in km)
}

// PrepareJSON converts sql.NullString fields to regular strings for JSON
func (p *Place) PrepareJSON() {
	if p.Address.Valid {
		p.AddressStr = p.Address.String
	}
	if p.MapsEmbed.Valid {
		p.MapsEmbedStr = p.MapsEmbed.String
	}
	if p.Description.Valid {
		p.DescriptionStr = p.Description.String
	}
	if p.Facilities.Valid {
		p.FacilitiesStr = p.Facilities.String
	}
	if p.TicketPrice.Valid {
		p.TicketPriceStr = p.TicketPrice.String
	}
	if p.OpeningHours.Valid {
		p.OpeningHoursStr = p.OpeningHours.String
	}
	if p.Route.Valid {
		p.RouteStr = p.Route.String
	}
}

type PlaceImage struct {
	ID        int64     `json:"id"`
	PlaceID   int64     `json:"place_id"`
	ImageURL  string    `json:"image_url"`
	IsPrimary bool      `json:"is_primary"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// PlaceListItem is a simplified version for list responses
type PlaceListItem struct {
	ID        int64   `json:"id"`
	Nama      string  `json:"nama"`
	Slug      string  `json:"slug"`
	Category  string  `json:"category"`
	Province  string  `json:"province"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	ImageURL  string  `json:"image_url,omitempty"`
	Distance  float64 `json:"distance,omitempty"`
}

// NearbyPlace represents a nearby place with distance
type NearbyPlace struct {
	ID        int64   `json:"id"`
	Nama      string  `json:"nama"`
	Slug      string  `json:"slug"`
	Category  string  `json:"category"`
	ImageURL  string  `json:"image_url,omitempty"`
	Distance  float64 `json:"distance"` // in km
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// CreatePlaceRequest represents the request to create a new place
type CreatePlaceRequest struct {
	Nama         string  `json:"nama" binding:"required"`
	CategoryID   int64   `json:"category_id"`
	Address      string  `json:"address"`
	MapsEmbed    string  `json:"maps_embed"`
	Description  string  `json:"description"`
	Facilities   string  `json:"facilities"`
	TicketPrice  string  `json:"ticket_price"`
	OpeningHours string  `json:"opening_hours"`
	Route        string  `json:"route"`
	Province     string  `json:"province" binding:"required"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	IsPublished  bool    `json:"is_published"`
}

// UpdatePlaceRequest represents the request to update a place
type UpdatePlaceRequest struct {
	Nama         string  `json:"nama"`
	CategoryID   int64   `json:"category_id"`
	Address      string  `json:"address"`
	MapsEmbed    string  `json:"maps_embed"`
	Description  string  `json:"description"`
	Facilities   string  `json:"facilities"`
	TicketPrice  string  `json:"ticket_price"`
	OpeningHours string  `json:"opening_hours"`
	Route        string  `json:"route"`
	Province     string  `json:"province"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	IsPublished  *bool   `json:"is_published"`
}
