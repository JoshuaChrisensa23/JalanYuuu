package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
	"jalanyuu-shared/pkg/utils"
)

type OwnerClaimHandler struct {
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

// SubmitOwnerClaim godoc
// @Summary      Ajukan klaim atau pendaftaran Owner (UC-11)
// @Description  Pengguna terdaftar mengajukan klaim destinasi yang ada atau mendaftarkan destinasi baru dengan bukti kepemilikan rahasia
// @Tags         Owner Claims
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      SubmitOwnerClaimRequest  true  "Data pengajuan klaim Owner"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /owner-claims [post]
func (h *OwnerClaimHandler) SubmitOwnerClaim(c *gin.Context) {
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
// @Tags         Owner Claims
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.APIResponse
// @Router       /owner-claims/me [get]
func (h *OwnerClaimHandler) ListMyOwnerClaims(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)
	var claims []models.OwnerClaim
	if err := h.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&claims).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to list claims", err.Error())
		return
	}
	utils.Success(c, "Owner claims retrieved", claims)
}
