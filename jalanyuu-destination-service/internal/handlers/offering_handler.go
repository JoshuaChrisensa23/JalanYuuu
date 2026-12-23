package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
	"jalanyuu-destination-service/internal/services"
	"jalanyuu-shared/pkg/utils"
)

type OfferingHandler struct {
	DB *gorm.DB
}

type OfferingRequest struct {
	OfferingType  string         `json:"offering_type" example:"menu_item"`
	CategoryGroup string         `json:"category_group" example:"Makanan Utama"`
	Name          string         `json:"name" binding:"required,min=2,max=160" example:"Nasi Goreng Kampung"`
	Description   string         `json:"description" example:"Disajikan dengan telur mata sapi, sate ayam, dan kerupuk"`
	Price         float64        `json:"price" binding:"gte=0" example:"45000"`
	PriceUnit     string         `json:"price_unit" example:"porsi"`
	ImageURL      string         `json:"image_url" example:"https://cdn.jalanyuu.id/menu/nasgor.jpg"`
	IsAvailable   *bool          `json:"is_available" example:"true"`
	Attributes    models.JSONMap `json:"attributes"`
	SortOrder     int            `json:"sort_order" example:"1"`
}

type BulkOfferingsRequest struct {
	Items []OfferingRequest `json:"items" binding:"required,min=1,dive"`
}

type UpdateOfferingRequest struct {
	OfferingType  *string        `json:"offering_type"`
	CategoryGroup *string        `json:"category_group"`
	Name          *string        `json:"name"`
	Description   *string        `json:"description"`
	Price         *float64       `json:"price"`
	PriceUnit     *string        `json:"price_unit"`
	ImageURL      *string        `json:"image_url"`
	IsAvailable   *bool          `json:"is_available"`
	Attributes    models.JSONMap `json:"attributes"`
	SortOrder     *int           `json:"sort_order"`
}

// GetCategoryOfferingSchema godoc
// @Summary      Skema offering berdasarkan kategori
// @Description  Mengembalikan template/panduan field untuk kategori tertentu (menu_item untuk restoran/cafe, room_tier untuk hotel, ticket_tier untuk wisata/hiburan)
// @Tags         Offerings
// @Produce      json
// @Param        slug  path      string  true  "Slug kategori (mis. restoran, hotel, keluarga, alam)"
// @Success      200   {object}  utils.APIResponse
// @Router       /categories/{slug}/offering-schema [get]
func (h *OfferingHandler) GetCategoryOfferingSchema(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	schema := services.GetOfferingSchema(slug)
	utils.Success(c, "Offering schema retrieved", schema)
}

// ListDestinationOfferings godoc
// @Summary      Daftar menu, level kamar, atau level tiket destinasi
// @Description  Mengambil daftar menu makanan (restoran/cafe), level kamar (hotel), atau level tiket/wahana (tempat hiburan/wisata) milik suatu destinasi
// @Tags         Offerings
// @Produce      json
// @Param        id              path      int     true   "ID Destinasi"
// @Param        offering_type   query     string  false  "Filter tipe (menu_item, room_tier, ticket_tier, package, facility)"
// @Param        category_group  query     string  false  "Filter sub-kategori (mis. Makanan Utama, Deluxe, Tiket VIP)"
// @Param        is_available    query     bool    false  "Filter ketersediaan (true/false)"
// @Success      200             {object}  utils.APIResponse
// @Failure      404             {object}  utils.APIResponse
// @Router       /destinations/{id}/offerings [get]
func (h *OfferingHandler) ListDestinationOfferings(c *gin.Context) {
	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return
	}

	var dest models.Destination
	if err := h.DB.Preload("Category").First(&dest, destID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return
	}

	query := h.DB.Where("destination_id = ?", dest.ID)
	if oType := strings.TrimSpace(c.Query("offering_type")); oType != "" {
		if !services.IsValidOfferingType(oType) {
			utils.Error(c, http.StatusBadRequest, "Invalid offering_type", "must be one of menu_item, room_tier, ticket_tier, package, facility")
			return
		}
		query = query.Where("offering_type = ?", strings.ToLower(oType))
	}
	if group := strings.TrimSpace(c.Query("category_group")); group != "" {
		query = query.Where("LOWER(category_group) = ?", strings.ToLower(group))
	}
	if availStr := c.Query("is_available"); availStr != "" {
		if avail, err := strconv.ParseBool(availStr); err == nil {
			query = query.Where("is_available = ?", avail)
		}
	}

	var offerings []models.DestinationOffering
	if err := query.Order("sort_order asc, price asc, id asc").Find(&offerings).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to list offerings", err.Error())
		return
	}

	utils.Success(c, "Destination offerings retrieved", gin.H{
		"destination_id": dest.ID,
		"category":       dest.Category.Slug,
		"schema":         services.GetOfferingSchema(dest.Category.Slug),
		"items":          offerings,
	})
}

// CreateOffering godoc
// @Summary      Tambah menu / level kamar / level tiket (Owner / Admin)
// @Description  Menambahkan item penawaran pada destinasi sesuai kategorinya. Jika offering_type dikosongkan, otomatis disesuaikan dengan kategori destinasi.
// @Tags         Offerings
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int              true  "ID Destinasi"
// @Param        body  body      OfferingRequest  true  "Data menu / level kamar / level tiket"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Failure      403   {object}  utils.APIResponse
// @Router       /owner/destinations/{id}/offerings [post]
func (h *OfferingHandler) CreateOffering(c *gin.Context) {
	dest, ok := h.authorizeDestinationOwnerOrAdmin(c)
	if !ok {
		return
	}

	var req OfferingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	offering, err := buildOfferingFromRequest(dest, req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid offering data", err.Error())
		return
	}

	if err := h.DB.Create(&offering).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create offering", err.Error())
		return
	}

	utils.Created(c, "Offering created", offering)
}

// BulkCreateOfferings godoc
// @Summary      Tambah banyak menu / level kamar / level tiket sekaligus (Owner / Admin)
// @Description  Menambahkan beberapa item sekaligus (misalnya seluruh daftar menu restoran atau semua tipe kamar hotel) dalam satu transaksi
// @Tags         Offerings
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                   true  "ID Destinasi"
// @Param        body  body      BulkOfferingsRequest  true  "Daftar item penawaran"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Failure      403   {object}  utils.APIResponse
// @Router       /owner/destinations/{id}/offerings/bulk [post]
func (h *OfferingHandler) BulkCreateOfferings(c *gin.Context) {
	dest, ok := h.authorizeDestinationOwnerOrAdmin(c)
	if !ok {
		return
	}

	var req BulkOfferingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	offerings := make([]models.DestinationOffering, 0, len(req.Items))
	for _, item := range req.Items {
		offering, err := buildOfferingFromRequest(dest, item)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "Invalid offering item", err.Error())
			return
		}
		offerings = append(offerings, offering)
	}

	if err := h.DB.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&offerings).Error
	}); err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create offerings", err.Error())
		return
	}

	utils.Created(c, "Offerings created", offerings)
}

// UpdateOffering godoc
// @Summary      Perbarui menu / level kamar / level tiket (Owner / Admin)
// @Description  Memperbarui item penawaran milik destinasi Owner terkait
// @Tags         Offerings
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id          path      int                    true  "ID Destinasi"
// @Param        offeringId  path      int                    true  "ID Offering"
// @Param        body        body      UpdateOfferingRequest  true  "Data pembaruan"
// @Success      200         {object}  utils.APIResponse
// @Failure      403         {object}  utils.APIResponse
// @Failure      404         {object}  utils.APIResponse
// @Router       /owner/destinations/{id}/offerings/{offeringId} [put]
func (h *OfferingHandler) UpdateOffering(c *gin.Context) {
	dest, ok := h.authorizeDestinationOwnerOrAdmin(c)
	if !ok {
		return
	}

	offeringID, err := strconv.Atoi(c.Param("offeringId"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid offering ID", err.Error())
		return
	}

	var offering models.DestinationOffering
	if err := h.DB.Where("id = ? AND destination_id = ?", offeringID, dest.ID).First(&offering).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Offering not found", err.Error())
		return
	}

	var req UpdateOfferingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	if req.OfferingType != nil {
		resolved, err := services.ResolveOfferingType(dest.Category.Slug, *req.OfferingType)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "Invalid offering_type", err.Error())
			return
		}
		offering.OfferingType = resolved
	}
	if req.CategoryGroup != nil {
		offering.CategoryGroup = strings.TrimSpace(*req.CategoryGroup)
	}
	if req.Name != nil {
		offering.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		offering.Description = strings.TrimSpace(*req.Description)
	}
	if req.Price != nil {
		if *req.Price < 0 {
			utils.Error(c, http.StatusBadRequest, "Invalid price", "price must be >= 0")
			return
		}
		offering.Price = *req.Price
	}
	if req.PriceUnit != nil {
		offering.PriceUnit = strings.TrimSpace(*req.PriceUnit)
	}
	if req.ImageURL != nil {
		offering.ImageURL = strings.TrimSpace(*req.ImageURL)
	}
	if req.IsAvailable != nil {
		offering.IsAvailable = *req.IsAvailable
	}
	if req.Attributes != nil {
		offering.Attributes = req.Attributes
	}
	if req.SortOrder != nil {
		offering.SortOrder = *req.SortOrder
	}

	if err := h.DB.Save(&offering).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to update offering", err.Error())
		return
	}

	utils.Success(c, "Offering updated", offering)
}

// DeleteOffering godoc
// @Summary      Hapus menu / level kamar / level tiket (Owner / Admin)
// @Description  Menghapus item penawaran dari destinasi milik Owner
// @Tags         Offerings
// @Produce      json
// @Security     BearerAuth
// @Param        id          path      int  true  "ID Destinasi"
// @Param        offeringId  path      int  true  "ID Offering"
// @Success      200         {object}  utils.APIResponse
// @Failure      403         {object}  utils.APIResponse
// @Router       /owner/destinations/{id}/offerings/{offeringId} [delete]
func (h *OfferingHandler) DeleteOffering(c *gin.Context) {
	dest, ok := h.authorizeDestinationOwnerOrAdmin(c)
	if !ok {
		return
	}

	offeringID, err := strconv.Atoi(c.Param("offeringId"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid offering ID", err.Error())
		return
	}

	res := h.DB.Where("id = ? AND destination_id = ?", offeringID, dest.ID).Delete(&models.DestinationOffering{})
	if res.Error != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to delete offering", res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		utils.Error(c, http.StatusNotFound, "Offering not found", "")
		return
	}

	utils.Success(c, "Offering deleted", nil)
}

func (h *OfferingHandler) authorizeDestinationOwnerOrAdmin(c *gin.Context) (*models.Destination, bool) {
	destID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid destination ID", err.Error())
		return nil, false
	}

	var dest models.Destination
	if err := h.DB.Preload("Category").First(&dest, destID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Destination not found", err.Error())
		return nil, false
	}

	userID := c.GetUint(middleware.ContextUserIDKey)
	role, _ := c.Get(middleware.ContextRoleKey)
	isAdmin := role == models.RoleAdmin
	isOwner := dest.OwnerID != nil && *dest.OwnerID == userID

	if !isAdmin && !isOwner {
		utils.Error(c, http.StatusForbidden, "Forbidden", "you do not own this destination")
		return nil, false
	}

	return &dest, true
}

func buildOfferingFromRequest(dest *models.Destination, req OfferingRequest) (models.DestinationOffering, error) {
	resolvedType, err := services.ResolveOfferingType(dest.Category.Slug, req.OfferingType)
	if err != nil {
		return models.DestinationOffering{}, err
	}

	priceUnit := strings.TrimSpace(req.PriceUnit)
	if priceUnit == "" {
		priceUnit = services.DefaultPriceUnit(resolvedType)
	}

	isAvailable := true
	if req.IsAvailable != nil {
		isAvailable = *req.IsAvailable
	}

	attrs := req.Attributes
	if attrs == nil {
		attrs = make(models.JSONMap)
	}

	return models.DestinationOffering{
		DestinationID: dest.ID,
		OfferingType:  resolvedType,
		CategoryGroup: strings.TrimSpace(req.CategoryGroup),
		Name:          strings.TrimSpace(req.Name),
		Description:   strings.TrimSpace(req.Description),
		Price:         req.Price,
		PriceUnit:     priceUnit,
		ImageURL:      strings.TrimSpace(req.ImageURL),
		IsAvailable:   isAvailable,
		Attributes:    attrs,
		SortOrder:     req.SortOrder,
	}, nil
}
