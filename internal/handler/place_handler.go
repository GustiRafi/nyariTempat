package handler

import (
	"net/http"
	"nyariTempat/internal/model"
	"nyariTempat/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PlaceHandler struct {
	Service *service.PlaceService
}

// GetPlaces handles GET /api/v1/places
// @Summary Get all places with pagination
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20) maximum(100)
func (h *PlaceHandler) GetPlaces(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	result, err := h.Service.GetPlaces(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// SearchPlaces handles GET /api/v1/places/search
// @Summary Search places
// @Param q query string false "Search query"
// @Param category query string false "Category slug"
// @Param province query string false "Province name"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
func (h *PlaceHandler) SearchPlaces(c *gin.Context) {
	query := c.Query("q")
	category := c.Query("category")
	province := c.Query("province")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	result, err := h.Service.SearchPlaces(query, category, province, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetNearbyPlaces handles GET /api/v1/places/nearby
// @Summary Get nearby places
// @Param lat query number true "Latitude"
// @Param long query number true "Longitude"
// @Param radius query int false "Radius in km" default(10) maximum(100)
func (h *PlaceHandler) GetNearbyPlaces(c *gin.Context) {
	latStr := c.Query("lat")
	longStr := c.Query("long")

	if latStr == "" || longStr == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "bad_request",
			Message: "lat and long parameters are required",
		})
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "bad_request",
			Message: "invalid lat parameter",
		})
		return
	}

	long, err := strconv.ParseFloat(longStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "bad_request",
			Message: "invalid long parameter",
		})
		return
	}

	radius, _ := strconv.Atoi(c.DefaultQuery("radius", "10"))

	result, err := h.Service.GetNearbyPlaces(lat, long, radius)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetPlaceDetail handles GET /api/v1/places/:slug
// @Summary Get place detail by slug
// @Param slug path string true "Place slug"
func (h *PlaceHandler) GetPlaceDetail(c *gin.Context) {
	slug := c.Param("slug")

	if slug == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "bad_request",
			Message: "slug parameter is required",
		})
		return
	}

	result, err := h.Service.GetPlaceDetail(slug)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	if result == nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse{
			Error:   "not_found",
			Message: "place not found",
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetCategories handles GET /api/v1/categories
// @Summary Get all categories
func (h *PlaceHandler) GetCategories(c *gin.Context) {
	categories, err := h.Service.GetCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": categories,
	})
}
