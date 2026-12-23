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

type OwnerReplyHandler struct {
	DB *gorm.DB
}

type ReplyReviewRequest struct {
	Reply string `json:"reply" binding:"required,min=2" example:"Terima kasih atas kunjungannya!"`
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
func (h *OwnerReplyHandler) ReplyReview(c *gin.Context) {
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
