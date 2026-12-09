package ticket

import (
	"errors"
	"net/http"
	"strconv"

	"ticketing-api/internal/platform/response"
	
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *gin.Context) {
	var filter TicketFilter

	if err := c.ShouldBindQuery(&filter); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
	}

	tickets, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed fetching ticket list")
		return
	}
	response.OK(c, http.StatusOK, tickets)
}

func (h *Handler) GetById(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	
	t, err := h.svc.GetById(c.Request.Context(), id)
	if errors.Is(err, ErrTicketNotFound) {
		response.Error(c, http.StatusNotFound, "tiket tidak ditemukan")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed fetching detail ticket")
		return
	}

	response.OK(c, http.StatusOK, t)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	t, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed create ticket")
		return
	}

	response.OK(c, http.StatusCreated, t)
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req UpdateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	t, err := h.svc.Update(c.Request.Context(), id, req)
	if errors.Is(err, ErrTicketNotFound) {
		response.Error(c, http.StatusNotFound, "ticket not found")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed updating ticket")
		return
	}

	response.OK(c, http.StatusOK, t)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	err := h.svc.Delete(c.Request.Context(), id)
	if errors.Is(err, ErrTicketNotFound) {
		response.Error(c, http.StatusNotFound, "ticket not found")
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed deleting ticket")
	}
	response.OK(c, http.StatusOK, gin.H{"deleted": true})
}

func parseID(c *gin.Context) (uint, bool) {
	rawID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || rawID == 0 {
		response.Error(c, http.StatusBadRequest, "id tiket tidak valid")
		return 0, false
	}
	return uint(rawID), true
}