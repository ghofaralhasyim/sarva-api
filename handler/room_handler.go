package handler

import (
	"net/http"
	"sarvaapi/repository"
	"sarvaapi/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	roomRepo    *repository.RoomRepository
	roomService *service.RoomService
}

func NewRoomHandler(roomRepo *repository.RoomRepository, roomService *service.RoomService) *RoomHandler {
	return &RoomHandler{
		roomRepo:    roomRepo,
		roomService: roomService,
	}
}

func (h *RoomHandler) GetAvailableRooms(c *gin.Context) {
	// Get query parameters for date filtering
	checkInStr := c.Query("check_in_date")
	checkOutStr := c.Query("check_out_date")

	// If dates are not provided, return all rooms without availability calculation
	if checkInStr == "" || checkOutStr == "" {
		rooms, err := h.roomRepo.GetAll()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch rooms"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":    rooms,
			"message": "Provide check_in_date and check_out_date query parameters (format: YYYY-MM-DD) to see availability",
		})
		return
	}

	// Parse dates
	checkIn, err := time.Parse("2006-01-02", checkInStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid check_in_date format. Use YYYY-MM-DD"})
		return
	}

	checkOut, err := time.Parse("2006-01-02", checkOutStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid check_out_date format. Use YYYY-MM-DD"})
		return
	}

	// Validate dates
	if checkOut.Before(checkIn) || checkOut.Equal(checkIn) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "check_out_date must be after check_in_date"})
		return
	}

	// Get rooms with availability
	rooms, availabilities, err := h.roomRepo.GetAllWithAvailability(checkIn, checkOut)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch rooms with availability"})
		return
	}

	// Build response with availability info
	var response []map[string]interface{}
	for i, room := range rooms {
		response = append(response, map[string]interface{}{
			"id":                   room.ID,
			"name":                 room.Name,
			"description":          room.Description,
			"capacity":             room.Capacity,
			"price_per_night":      room.PricePerNight,
			"price_with_breakfast": room.PriceWithBreakfast,
			"total_stock":          room.TotalStock,
			"image_url":            room.ImageURL,
			"available_rooms":      availabilities[i],
			"is_available":         availabilities[i] > 0,
		})
	}

	nights := int(checkOut.Sub(checkIn).Hours() / 24)

	c.JSON(http.StatusOK, gin.H{
		"data": response,
		"search_params": map[string]interface{}{
			"check_in_date":  checkInStr,
			"check_out_date": checkOutStr,
			"nights":         nights,
		},
	})
}

func (h *RoomHandler) GetRoomByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}

	room, err := h.roomRepo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": room})
}

func (h *RoomHandler) UpdateRoom(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}

	var req service.UpdateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	room, err := h.roomService.UpdateRoom(uint(id), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Room updated successfully",
		"data":    room,
	})
}
