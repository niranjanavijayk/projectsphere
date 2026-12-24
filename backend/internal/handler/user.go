package handler // Part of the "handler" package

// Imports
import (
	"net/http"
	"strconv"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

// Data shape: user handler
type UserHandler struct {
	users *service.UserService
}

// Create a new user handler
func NewUserHandler(users *service.UserService) *UserHandler {
	// Return the result
	return &UserHandler{users: users}
}

// HANDLER: Add a new record
func (h *UserHandler) Create(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Empty struct to hold the request body
	var req dto.CreateUserRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Call create, get u
	u, err := h.users.Create(c.Request.Context(), a, req)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 201: created, send the new record
	c.JSON(http.StatusCreated, toUserResponse(u))
}

// HANDLER: Get a page of records
func (h *UserHandler) List(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read page, search and sort
	p := parseList(c)
	f := service.UserListFilter{Role: c.Query("role")} // Build f

	// Check the condition
	if raw := c.Query("active"); raw != "" {
		// Call parse bool, get v
		v, err := strconv.ParseBool(raw)

		// Stop if something failed
		if err != nil {
			// Reply 400 bad request
			badRequest(c, "invalid active")

			// Stop here
			return
		}

		// Set active
		f.Active = &v
	}

	// Call list and get results
	items, total, err := h.users.List(c.Request.Context(), a, f, p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toUserResponse), p.Page, p.PageSize, total))
}

// HANDLER: Get one record
func (h *UserHandler) Get(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call get, get u
	u, err := h.users.Get(c.Request.Context(), a, id)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, toUserResponse(u))
}

// HANDLER: Change a record
func (h *UserHandler) Update(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Empty struct to hold the request body
	var req dto.UpdateUserRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "invalid request")

		// Stop here
		return
	}

	// Call update, get u
	u, err := h.users.Update(c.Request.Context(), a, id, req)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, toUserResponse(u))
}
