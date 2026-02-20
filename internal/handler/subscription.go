package handler

import (
	"errors"
	domainErr "httphands/internal/domain/error"
	"httphands/internal/domain/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary      Create a new subscription
// @Description  Create a new subscription for a user
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        input body model.Subscription true "Subscription info"
// @Success      200  {object}  model.ResponseCreate
// @Failure      400  {object}  model.ResponseError
// @Failure      500  {object}  model.ResponseError
// @Router       /subscriptions/create [post]
func (h *Handler) CreateSubscription(c *gin.Context) {
	var input model.Subscription
	if err := c.BindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.us.CreateSubscription(c.Request.Context(), &input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":     id,
		"status": "created",
	})
}

// @Summary      Get total subscription sum
// @Description  Calculate total spent money for a user by period and service
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// ИСПОЛЬЗУЕМ default() ДЛЯ АВТОЗАПОЛНЕНИЯ ПОЛЕЙ:
// @Param        user_id query string true "User ID" default(a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11)
// @Param        service_name query string false "Service Name" default(Netflix)
// @Param        start_date query string false "Start Date" default(2024-01-01T00:00:00Z)
// @Param        end_date query string false "End Date" default(2024-12-31T00:00:00Z)
// @Success      200  {object}  map[string]interface{}
// ...
// @Router       /subscriptions/total [get]
func (h *Handler) GetByPeriod(c *gin.Context) {
	var input model.GetByPeriodIn

	if err := c.ShouldBindQuery(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	total, err := h.us.GetByPeriod(c.Request.Context(), &input)
	if err != nil {
		if errors.Is(err, domainErr.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":   input.UserID,
		"total_sum": total,
		"status":    "OK",
	})
}

func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is empty"})
		return
	}
	var input model.Subscription
	if err := c.BindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ID = id
	err := h.us.Update(c.Request.Context(), &input)
	if err != nil {
		if errors.Is(err, domainErr.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "updated",
	})
}

func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty id param"})
		return
	}

	err := h.us.Delete(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domainErr.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "deleted",
	})
}
