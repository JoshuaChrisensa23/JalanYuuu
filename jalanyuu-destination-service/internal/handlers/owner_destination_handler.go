package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
	"jalanyuu-shared/pkg/utils"
)

type OwnerDestinationHandler struct {
	DB *gorm.DB
}

type CreateOwnerDestinationRequest struct {
	CategoryID       uint    `json:"category_id" binding:"required" example:"1"`
	Name             string  `json:"name" binding:"required,min=3,max=160" example:"Kopi Senja Lereng"`
	Description      string  `json:"description" example:"Kafe dengan pemandangan gunung"`
	Address          string  `json:"address" binding:"required" example:"Jl. Raya Puncak No. 45"`
	City             string  `json:"city" binding:"required" example:"Bogor"`
	Latitude         float64 `json:"latitude" binding:"required" example:"-6.7024"`
	Longitude        float64 `json:"longitude" binding:"required" example:"106.9951"`
	TicketPrice      string  `json:"ticket_price" example:"Gratis (Min. order Rp 25.000)"`
	OperationalHours string  `json:"operational_hours" example:"08:00 - 22:00"`
	CurrentCondition string  `json:"current_condition" example:"Cerah, parkir tersedia"`
}

type UpdateOwnerDestinationRequest struct {
	CategoryID       *uint    `json:"category_id"`
	Name             *string  `json:"name"`
	Description      *string  `json:"description"`
	Address          *string  `json:"address"`
	City             *string  `json:"city"`
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
	TicketPrice      *string  `json:"ticket_price"`
	OperationalHours *string  `json:"operational_hours"`
	IsOpen           *bool    `json:"is_open"`
	CurrentCondition *string  `json:"current_condition"`
}

type UpdateConditionRequest struct {
	IsOpen           *bool  `json:"is_open"`
	CurrentCondition string `json:"current_condition" binding:"required,min=3" example:"Ramai lancar, cuaca cerah"`
}

// CreateOwnerDestination godoc
// @Summary      Owner tambah destinasi baru (UC-13)
// @Description  Owner terverifikasi menambahkan destinasi baru (status awal pending persetujuan Admin)
// @Tags         Owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateOwnerDestinationRequest  true  "Data destinasi baru"
// @Success      201   {object}  utils.APIResponse
// @Router       /owner/destinations [post]
func (h *OwnerDestinationHandler) CreateOwnerDestination(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var req CreateOwnerDestinationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	now := time.Now()
	dest := models.Destination{
		OwnerID:              &userID,
		CategoryID:           req.CategoryID,
		Name:                 strings.TrimSpace(req.Name),
		Description:          strings.TrimSpace(req.Description),
		Address:              strings.TrimSpace(req.Address),
		City:                 strings.TrimSpace(req.City),
		Latitude:             req.Latitude,
		Longitude:            req.Longitude,
		TicketPrice:          strings.TrimSpace(req.TicketPrice),
		OperationalHours:     strings.TrimSpace(req.OperationalHours),
		IsOpen:               true,
		CurrentCondition:     strings.TrimSpace(req.CurrentCondition),
		ConditionUpdatedAt:   &now,
		ConditionUpdatedByID: &userID,
		Status:               models.StatusPending,
	}

	if err := h.DB.Create(&dest).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create destination", err.Error())
		return
	}

	utils.Created(c, "Destination created and awaiting Admin approval", dest)
}

// UpdateOwnerDestination godoc
// @Summary      Owner perbarui data destinasi miliknya (UC-13)
// @Description  Memperbarui informasi destinasi milik Owner. Ditolak (403) jika destinasi bukan milik Owner tersebut.
// @Tags         Owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                            true  "ID Destinasi"
// @Param        body  body      UpdateOwnerDestinationRequest  true  "Data pembaruan"
// @Success      200   {object}  utils.APIResponse
// @Failure      403   {object}  utils.APIResponse
// @Router       /owner/destinations/{id} [put]
func (h *OwnerDestinationHandler) UpdateOwnerDestination(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.First(&dest, destID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	if dest.OwnerID == nil || *dest.OwnerID != userID {
		utils.Error(c, http.StatusForbidden, "Forbidden", "you do not own this destination")
		return
	}

	var req UpdateOwnerDestinationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	if req.CategoryID != nil {
		dest.CategoryID = *req.CategoryID
	}
	if req.Name != nil {
		dest.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		dest.Description = strings.TrimSpace(*req.Description)
	}
	if req.Address != nil {
		dest.Address = strings.TrimSpace(*req.Address)
	}
	if req.City != nil {
		dest.City = strings.TrimSpace(*req.City)
	}
	if req.Latitude != nil {
		dest.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		dest.Longitude = *req.Longitude
	}
	if req.TicketPrice != nil {
		dest.TicketPrice = strings.TrimSpace(*req.TicketPrice)
	}
	if req.OperationalHours != nil {
		dest.OperationalHours = strings.TrimSpace(*req.OperationalHours)
	}
	if req.IsOpen != nil {
		dest.IsOpen = *req.IsOpen
	}
	if req.CurrentCondition != nil {
		now := time.Now()
		dest.CurrentCondition = strings.TrimSpace(*req.CurrentCondition)
		dest.ConditionUpdatedAt = &now
		dest.ConditionUpdatedByID = &userID
	}

	if err := h.DB.Save(&dest).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update destination", err.Error())
		return
	}

	utils.Success(c, "Destination updated", dest)
}

// UpdateDestinationCondition godoc
// @Summary      Konfirmasi kondisi terkini destinasi (Owner / Guider+)
// @Description  Memperbarui kondisi lapangan & status buka destinasi dengan stempel waktu konfirmasi terakhir
// @Tags         Owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                     true  "ID Destinasi"
// @Param        body  body      UpdateConditionRequest  true  "Kondisi terkini"
// @Success      200   {object}  utils.APIResponse
// @Failure      403   {object}  utils.APIResponse
// @Router       /destinations/{id}/condition [patch]
func (h *OwnerDestinationHandler) UpdateDestinationCondition(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.First(&dest, destID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found", err.Error())
		return
	}

	isOwner := dest.OwnerID != nil && *dest.OwnerID == user.ID
	isGuiderOrAdmin := user.Level >= models.LevelGuider || user.Role == models.RoleAdmin
	if !isOwner && !isGuiderOrAdmin {
		utils.Error(c, http.StatusForbidden, "Forbidden", "only the destination Owner or Guider+ contributors can update field conditions")
		return
	}

	var req UpdateConditionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	now := time.Now()
	dest.CurrentCondition = strings.TrimSpace(req.CurrentCondition)
	dest.ConditionUpdatedAt = &now
	dest.ConditionUpdatedByID = &userID
	if req.IsOpen != nil && isOwner {
		dest.IsOpen = *req.IsOpen
	}

	if err := h.DB.Save(&dest).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update condition", err.Error())
		return
	}

	utils.Success(c, "Destination condition confirmed", dest)
}
