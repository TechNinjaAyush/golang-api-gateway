package api

import (
	"llm-gateway/model"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) InsertIntoTenants(c *gin.Context) {

	var Tenant model.Tenant

	if err := c.ShouldBindJSON(&Tenant); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	//inserting into db
	var id string

	err := h.DB.QueryRow(
		c.Request.Context(),
		`INSERT INTO tenants (name)
         VALUES ($1)
         RETURNING id`,
		Tenant.Name,
	).Scan(&id)

	if err != nil {
		slog.Error("failed to insert tenant", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create tenant"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler)InsertIntoUsers(c * gin.Context){

	
}
