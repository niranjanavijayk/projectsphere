package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/dto"
	"projectsphere/internal/middleware"
	"projectsphere/internal/repository"
	"projectsphere/internal/service"
)

type TenantHandler struct {
	tenants *service.TenantService
}

func NewTenantHandler(tenants *service.TenantService) *TenantHandler {
	return &TenantHandler{tenants: tenants}
}

func (h *TenantHandler) Create(c *gin.Context) {
	var req dto.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})
		return
	}
	id, err := h.tenants.Create(c.Request.Context(), platformActorID(c), repository.CreateTenantInput{
		Name:             req.Name,
		Code:             req.Code,
		ContactName:      req.ContactName,
		ContactEmail:     req.ContactEmail,
		OrgAdminName:     req.OrgAdminName,
		OrgAdminEmail:    req.OrgAdminEmail,
		OrgAdminPassword: req.OrgAdminPassword,
	})
	if errors.Is(err, service.ErrInvalid) {
		respondError(c, err)
		return
	}
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"code": "CONFLICT", "message": "tenant or organization admin already exists"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *TenantHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	items, total, err := h.tenants.List(c.Request.Context(), pageSize, (page-1)*pageSize, service.TenantFilter{
		Search: c.Query("q"), Status: c.Query("status"), Sort: c.Query("sort"), Desc: c.Query("order") == "desc",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR", "message": "could not list tenants"})
		return
	}
	result := make([]dto.TenantResponse, 0, len(items))
	for _, tenant := range items {
		result = append(result, dto.TenantResponse{
			ID:           tenant.ID,
			Name:         tenant.Name,
			Code:         tenant.Code,
			ContactName:  tenant.ContactName,
			ContactEmail: tenant.ContactEmail,
			Status:       tenant.Status.String(),
		})
	}
	c.JSON(http.StatusOK, gin.H{"data": result, "page": page, "page_size": pageSize, "total": total})
}

func (h *TenantHandler) SetStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid tenant id"})
		return
	}
	var req struct {
		Active bool `json:"active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})
		return
	}
	tenant, err := h.tenants.SetStatus(c.Request.Context(), platformActorID(c), id, req.Active)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": "tenant not found"})
		return
	}
	c.JSON(http.StatusOK, dto.TenantResponse{
		ID:           tenant.ID,
		Name:         tenant.Name,
		Code:         tenant.Code,
		ContactName:  tenant.ContactName,
		ContactEmail: tenant.ContactEmail,
		Status:       tenant.Status.String(),
	})
}

// platformActorID is the Super Admin's user id, taken from the verified JWT (0 if missing).
func platformActorID(c *gin.Context) int {
	if claims, ok := middleware.Claims(c); ok {
		return claims.UserID
	}
	return 0
}
