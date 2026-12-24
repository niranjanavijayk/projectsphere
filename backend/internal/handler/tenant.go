package handler // Part of the "handler" package

// Imports
import (
	"errors"
	"net/http"
	"strconv"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/dto"
	"projectsphere/internal/middleware"
	"projectsphere/internal/repository"
	"projectsphere/internal/service"
)

// Data shape: tenant handler
type TenantHandler struct {
	tenants *service.TenantService
}

// Create a new tenant handler
func NewTenantHandler(tenants *service.TenantService) *TenantHandler {
	// Return the result
	return &TenantHandler{tenants: tenants}
}

// HANDLER: Add a new record
func (h *TenantHandler) Create(c *gin.Context) {
	// Empty struct to hold the request body
	var req dto.CreateTenantRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply bad request with JSON
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})

		// Stop here
		return
	}

	// Call create, get id
	id, err := h.tenants.Create(c.Request.Context(), platformActorID(c), repository.CreateTenantInput{
		Name:             req.Name,             // Fill in name
		Code:             req.Code,             // Fill in code
		ContactName:      req.ContactName,      // Fill in contact name
		ContactEmail:     req.ContactEmail,     // Fill in contact email
		OrgAdminName:     req.OrgAdminName,     // Fill in org admin name
		OrgAdminEmail:    req.OrgAdminEmail,    // Fill in org admin email
		OrgAdminPassword: req.OrgAdminPassword, // Fill in org admin password
	})

	// Check the condition
	if errors.Is(err, service.ErrInvalid) {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}

	// Stop if something failed
	if err != nil {
		// Reply conflict with JSON
		c.JSON(http.StatusConflict, gin.H{"code": "CONFLICT", "message": "tenant or organization admin already exists"})

		// Stop here
		return
	}
	// 201: created, send the new record
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// HANDLER: Get a page of records
func (h *TenantHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// Check the condition
	if page < 1 {
		// Keep a value in page
		page = 1
	}

	// Check the condition
	if pageSize < 1 || pageSize > 100 {
		// Keep a value in page size
		pageSize = 20
	}

	// Call list and get results
	items, total, err := h.tenants.List(c.Request.Context(), pageSize, (page-1)*pageSize, service.TenantFilter{
		// Fill in search
		Search: c.Query("q"), Status: c.Query("status"), Sort: c.Query("sort"), Desc: c.Query("order") == "desc",
	})

	// Stop if something failed
	if err != nil {
		// Reply internal server error with JSON
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR", "message": "could not list tenants"})

		// Stop here
		return
	}

	// Result comes from make
	result := make([]dto.TenantResponse, 0, len(items))

	// Repeat for each of items
	for _, tenant := range items {
		// Result comes from append
		result = append(result, dto.TenantResponse{
			ID:           tenant.ID,              // Fill in id
			Name:         tenant.Name,            // Fill in name
			Code:         tenant.Code,            // Fill in code
			ContactName:  tenant.ContactName,     // Fill in contact name
			ContactEmail: tenant.ContactEmail,    // Fill in contact email
			Status:       tenant.Status.String(), // Fill in status
		})
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"data": result, "page": page, "page_size": pageSize, "total": total})
}

// HANDLER: Activate or deactivate
func (h *TenantHandler) SetStatus(c *gin.Context) {
	// Call atoi, get id
	id, err := strconv.Atoi(c.Param("id"))

	// Stop if something failed
	if err != nil {
		// Reply bad request with JSON
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid tenant id"})

		// Stop here
		return
	}
	var req struct {
		Active bool `json:"active"` // JSON field "active"
	}
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply bad request with JSON
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})

		// Stop here
		return
	}

	// Call set status, get tenant
	tenant, err := h.tenants.SetStatus(c.Request.Context(), platformActorID(c), id, req.Active)

	// Stop if something failed
	if err != nil {
		// Reply not found with JSON
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": "tenant not found"})

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.TenantResponse{
		ID:           tenant.ID,              // Fill in id
		Name:         tenant.Name,            // Fill in name
		Code:         tenant.Code,            // Fill in code
		ContactName:  tenant.ContactName,     // Fill in contact name
		ContactEmail: tenant.ContactEmail,    // Fill in contact email
		Status:       tenant.Status.String(), // Fill in status
	})
}

// platformActorID is the Super Admin's user id, taken from the verified JWT (0 if missing).
func platformActorID(c *gin.Context) int {
	// Check the condition
	if claims, ok := middleware.Claims(c); ok {
		return claims.UserID // Return the result
	}
	return 0 // Return the result
}
