package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"jalanyuu-be/internal/middleware"
	"jalanyuu-be/internal/models"
	"jalanyuu-be/internal/utils"
)

type OwnerHandler struct {
	DB *gorm.DB
}

type SubmitOwnerClaimRequest struct {
	DestinationID      *uint   `json:"destination_id" example:"1"`
	ClaimType          string  `json:"claim_type" binding:"required,oneof=claim_existing register_new" example:"claim_existing"`
	ProposedName       string  `json:"proposed_name" example:"Pantai Indah Nusantara"`
	ProposedCategoryID *uint   `json:"proposed_category_id" example:"1"`
	ProposedAddress    string  `json:"proposed_address" example:"Jl. Pantai Selatan No. 10"`
	ProposedCity       string  `json:"proposed_city" example:"Yogyakarta"`
	ProposedLat        float64 `json:"proposed_lat" example:"-8.0123"`
	ProposedLng        float64 `json:"proposed_lng" example:"110.3456"`
	ProofDocURL        string  `json:"proof_doc_url" binding:"required,url" example:"https://storage.jalanyuu.id/private/proof-123.pdf"`
	ProofNotes         string  `json:"proof_notes" example:"Surat izin usaha pariwisata dan foto lokasi"`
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

type ReplyReviewRequest struct {
	Reply string `json:"reply" binding:"required,min=2" example:"Terima kasih atas kunjungannya!"`
}

// SubmitOwnerClaim godoc
// @Summary      Ajukan klaim atau pendaftaran Owner (UC-11)
// @Description  Pengguna terdaftar mengajukan klaim destinasi yang ada atau mendaftarkan destinasi baru dengan bukti kepemilikan rahasia
// @Tags         Owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      SubmitOwnerClaimRequest  true  "Data pengajuan klaim Owner"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /owner-claims [post]
func (h *OwnerHandler) SubmitOwnerClaim(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var req SubmitOwnerClaimRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	if req.ClaimType == "claim_existing" && req.DestinationID == nil {
		utils.Error(c, http.StatusBadRequest, "destination_id is required for claim_existing", "")
		return
	}
	if req.ClaimType == "register_new" && (strings.TrimSpace(req.ProposedName) == "" || req.ProposedCategoryID == nil) {
		utils.Error(c, http.StatusBadRequest, "proposed_name and proposed_category_id are required for register_new", "")
		return
	}

	claim := models.OwnerClaim{
		UserID:             userID,
		DestinationID:      req.DestinationID,
		ClaimType:          req.ClaimType,
		ProposedName:       strings.TrimSpace(req.ProposedName),
		ProposedCategoryID: req.ProposedCategoryID,
		ProposedAddress:    strings.TrimSpace(req.ProposedAddress),
		ProposedCity:       strings.TrimSpace(req.ProposedCity),
		ProposedLat:        req.ProposedLat,
		ProposedLng:        req.ProposedLng,
		ProofDocURL:        strings.TrimSpace(req.ProofDocURL),
		ProofNotes:         strings.TrimSpace(req.ProofNotes),
		Status:             models.StatusPending,
	}

	if err := h.DB.Create(&claim).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to submit owner claim", err.Error())
		return
	}

	utils.Created(c, "Owner claim submitted for Admin verification", claim)
}

// ListMyOwnerClaims godoc
// @Summary      Status pengajuan klaim Owner saya
// @Description  Melihat riwayat dan status pengajuan klaim Owner milik pengguna yang sedang login
// @Tags         Owner
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.APIResponse
// @Router       /owner-claims/me [get]
func (h *OwnerHandler) ListMyOwnerClaims(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var claims []models.OwnerClaim
	if err := h.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&claims).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to list claims", err.Error())
		return
	}
	utils.Success(c, "Owner claims retrieved", claims)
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
func (h *OwnerHandler) CreateOwnerDestination(c *gin.Context) {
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
func (h *OwnerHandler) UpdateOwnerDestination(c *gin.Context) {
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
func (h *OwnerHandler) UpdateDestinationCondition(c *gin.Context) {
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

// ReplyReview godoc
// @Summary      Owner balas ulasan destinasi
// @Description  Owner membalas ulasan pengunjung pada destinasi miliknya sendiri
// @Tags         Owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                 true  "ID Ulasan"
// @Param        body  body      ReplyReviewRequest  true  "Balasan Owner"
// @Success      200   {object}  utils.APIResponse
// @Failure      403   {object}  utils.APIResponse
// @Router       /owner/reviews/{id}/reply [post]
func (h *OwnerHandler) ReplyReview(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	reviewID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid review ID", err.Error())
		return
	}

	var review models.Review
	if err := h.DB.First(&review, reviewID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Review not found", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.First(&dest, review.DestinationID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	if dest.OwnerID == nil || *dest.OwnerID != userID {
		utils.Error(c, http.StatusForbidden, "Forbidden", "you can only reply to reviews on your own destination")
		return
	}

	var req ReplyReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	now := time.Now()
	review.OwnerReply = strings.TrimSpace(req.Reply)
	review.OwnerRepliedAt = &now

	if err := h.DB.Save(&review).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to save reply", err.Error())
		return
	}

	utils.Success(c, "Reply posted", review)
}
