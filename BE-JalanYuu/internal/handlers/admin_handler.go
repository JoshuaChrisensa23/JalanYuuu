package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"gorm.io/gorm"

	"jalanyuu-be/internal/middleware"
	"jalanyuu-be/internal/models"
	"jalanyuu-be/internal/utils"
)

type AdminHandler struct {
	DB      *gorm.DB
	MongoDB *mongo.Database
}

type ReviewClaimRequest struct {
	Status     string `json:"status" binding:"required,oneof=approved rejected" example:"approved"`
	AdminNotes string `json:"admin_notes" example:"Bukti izin usaha valid dan terverifikasi"`
}

type UpdateDestStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=approved rejected pending" example:"approved"`
}

type ResolveReportRequest struct {
	Status     string `json:"status" binding:"required,oneof=resolved dismissed" example:"resolved"`
	HideTarget bool   `json:"hide_target" example:"true"`
}

type CategoryRequest struct {
	Name        string `json:"name" binding:"required" example:"Agrowisata"`
	Slug        string `json:"slug" binding:"required" example:"agrowisata"`
	IconKey     string `json:"icon_key" binding:"required" example:"pin-agro"`
	IconURL     string `json:"icon_url" example:"/assets/icons/agro.svg"`
	Description string `json:"description" example:"Wisata kebun dan pertanian"`
}

// ListOwnerClaims godoc
// @Summary      Daftar pengajuan klaim Owner (Admin - UC-12)
// @Description  Melihat pengajuan bukti kepemilikan Owner yang bersifat rahasia (khusus Admin)
// @Tags         Admin
// @Produce      json
// @Security     BearerAuth
// @Param        status  query     string  false  "Filter status (pending/approved/rejected)"
// @Success      200  {object}  utils.APIResponse
// @Router       /admin/owner-claims [get]
func (h *AdminHandler) ListOwnerClaims(c *gin.Context) {
	query := h.DB.Preload("User")
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var claims []models.OwnerClaim
	if err := query.Order("created_at desc").Find(&claims).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch owner claims", err.Error())
		return
	}
	utils.Success(c, "Owner claims retrieved", claims)
}

// ReviewOwnerClaim godoc
// @Summary      Verifikasi bukti klaim Owner (Admin - UC-12)
// @Description  Menyetujui atau menolak pengajuan Owner. Jika disetujui, peran pengguna menjadi owner dan destinasi tertaut ke pemiliknya.
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                 true  "ID Pengajuan"
// @Param        body  body      ReviewClaimRequest  true  "Keputusan Admin"
// @Success      200   {object}  utils.APIResponse
// @Router       /admin/owner-claims/{id} [patch]
func (h *AdminHandler) ReviewOwnerClaim(c *gin.Context) {
	adminID := c.GetUint(middleware.ContextUserIDKey)
	claimID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid claim ID", err.Error())
		return
	}

	var req ReviewClaimRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var claim models.OwnerClaim
	if err := h.DB.First(&claim, claimID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Owner claim not found", err.Error())
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		claim.Status = req.Status
		claim.AdminNotes = strings.TrimSpace(req.AdminNotes)
		claim.ReviewedBy = &adminID
		claim.ReviewedAt = &now
		if err := tx.Save(&claim).Error; err != nil {
			return err
		}

		if req.Status == models.StatusApproved {
			// Upgrade user role to owner unless already admin
			var applicant models.User
			if err := tx.First(&applicant, claim.UserID).Error; err == nil && applicant.Role == models.RoleUser {
				if err := tx.Model(&applicant).Update("role", models.RoleOwner).Error; err != nil {
					return err
				}
			}

			if claim.ClaimType == "claim_existing" && claim.DestinationID != nil {
				if err := tx.Model(&models.Destination{}).
					Where("id = ?", *claim.DestinationID).
					Update("owner_id", claim.UserID).Error; err != nil {
					return err
				}
			} else if claim.ClaimType == "register_new" && claim.ProposedCategoryID != nil {
				dest := models.Destination{
					OwnerID:    &claim.UserID,
					CategoryID: *claim.ProposedCategoryID,
					Name:       claim.ProposedName,
					Address:    claim.ProposedAddress,
					City:       claim.ProposedCity,
					Latitude:   claim.ProposedLat,
					Longitude:  claim.ProposedLng,
					IsOpen:     true,
					Status:     models.StatusApproved,
				}
				if err := tx.Create(&dest).Error; err != nil {
					return err
				}
				claim.DestinationID = &dest.ID
				if err := tx.Save(&claim).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to process owner claim", err.Error())
		return
	}

	utils.Success(c, "Owner claim reviewed", claim)
}

// UpdateDestinationStatus godoc
// @Summary      Setujui atau tolak destinasi (Admin - UC-10)
// @Description  Mengubah status moderasi destinasi (approved/rejected/pending)
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                      true  "ID Destinasi"
// @Param        body  body      UpdateDestStatusRequest  true  "Status baru"
// @Success      200   {object}  utils.APIResponse
// @Router       /admin/destinations/{id}/status [patch]
func (h *AdminHandler) UpdateDestinationStatus(c *gin.Context) {
	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	var req UpdateDestStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	if err := h.DB.Model(&models.Destination{}).Where("id = ?", destID).Update("status", req.Status).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update destination status", err.Error())
		return
	}

	utils.Success(c, "Destination status updated", gin.H{"id": destID, "status": req.Status})
}

// ListReports godoc
// @Summary      Daftar laporan ulasan/foto (Admin - UC-10)
// @Description  Menampilkan laporan moderasi dari pengguna
// @Tags         Admin
// @Produce      json
// @Security     BearerAuth
// @Param        status  query     string  false  "Filter status (pending/resolved/dismissed)"
// @Success      200  {object}  utils.APIResponse
// @Router       /admin/reports [get]
func (h *AdminHandler) ListReports(c *gin.Context) {
	query := h.DB.Model(&models.Report{})
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var reports []models.Report
	if err := query.Order("created_at desc").Find(&reports).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to list reports", err.Error())
		return
	}
	utils.Success(c, "Reports retrieved", reports)
}

// ResolveReport godoc
// @Summary      Tindak lanjuti laporan (Admin - UC-10)
// @Description  Menyelesaikan atau menolak laporan serta menyembunyikan ulasan/foto jika melanggar
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                   true  "ID Laporan"
// @Param        body  body      ResolveReportRequest  true  "Keputusan moderasi"
// @Success      200   {object}  utils.APIResponse
// @Router       /admin/reports/{id} [patch]
func (h *AdminHandler) ResolveReport(c *gin.Context) {
	adminID := c.GetUint(middleware.ContextUserIDKey)
	reportID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid report ID", err.Error())
		return
	}

	var req ResolveReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	var report models.Report
	if err := h.DB.First(&report, reportID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Report not found", err.Error())
		return
	}

	now := time.Now()
	report.Status = req.Status
	report.ReviewedBy = &adminID
	report.ReviewedAt = &now
	if err := h.DB.Save(&report).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update report", err.Error())
		return
	}

	if req.Status == models.StatusResolved && req.HideTarget {
		if report.TargetType == "review" {
			h.DB.Model(&models.Review{}).Where("id = ?", report.TargetID).Update("status", models.StatusHidden)
		} else if report.TargetType == "photo" && h.MongoDB != nil {
			if objID, err := bson.ObjectIDFromHex(report.TargetID); err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_, _ = h.MongoDB.Collection("destination_photos").UpdateOne(
					ctx,
					bson.M{"_id": objID},
					bson.M{"$set": bson.M{"status": models.StatusHidden}},
				)
			}
		}
	}

	utils.Success(c, "Report processed", report)
}

// CreateCategory godoc
// @Summary      Tambah kategori & ikon lokasi (Admin - UC-10)
// @Description  Menambahkan kategori destinasi baru beserta key/URL ikon peta
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CategoryRequest  true  "Data kategori"
// @Success      201   {object}  utils.APIResponse
// @Router       /admin/categories [post]
func (h *AdminHandler) CreateCategory(c *gin.Context) {
	var req CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	cat := models.Category{
		Name:        strings.TrimSpace(req.Name),
		Slug:        strings.ToLower(strings.TrimSpace(req.Slug)),
		IconKey:     strings.TrimSpace(req.IconKey),
		IconURL:     strings.TrimSpace(req.IconURL),
		Description: strings.TrimSpace(req.Description),
	}
	if err := h.DB.Create(&cat).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create category", err.Error())
		return
	}

	utils.Created(c, "Category created", cat)
}

// UpdateCategory godoc
// @Summary      Perbarui kategori & ikon lokasi (Admin - UC-10)
// @Description  Memperbarui nama, slug, atau ikon kategori destinasi
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int              true  "ID Kategori"
// @Param        body  body      CategoryRequest  true  "Data kategori"
// @Success      200   {object}  utils.APIResponse
// @Router       /admin/categories/{id} [put]
func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	catID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid category ID", err.Error())
		return
	}

	var cat models.Category
	if err := h.DB.First(&cat, catID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Category not found", err.Error())
		return
	}

	var req CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	cat.Name = strings.TrimSpace(req.Name)
	cat.Slug = strings.ToLower(strings.TrimSpace(req.Slug))
	cat.IconKey = strings.TrimSpace(req.IconKey)
	cat.IconURL = strings.TrimSpace(req.IconURL)
	cat.Description = strings.TrimSpace(req.Description)

	if err := h.DB.Save(&cat).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update category", err.Error())
		return
	}

	utils.Success(c, "Category updated", cat)
}

// DeleteCategory godoc
// @Summary      Hapus kategori (Admin - UC-10)
// @Description  Menghapus kategori destinasi berdasarkan ID
// @Tags         Admin
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "ID Kategori"
// @Success      200  {object}  utils.APIResponse
// @Router       /admin/categories/{id} [delete]
func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	catID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid category ID", err.Error())
		return
	}
	if err := h.DB.Delete(&models.Category{}, catID).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to delete category", err.Error())
		return
	}
	utils.Success(c, "Category deleted", nil)
}
