package main

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type TemperatureResponse struct {
	Value       float64 `json:"value"`
	Unit        string  `json:"unit"`
	Timestamp   string  `json:"timestamp"`
	Location    string  `json:"location"`
	Status      string  `json:"status"`
	SensorID    string  `json:"sensorId"`
	SensorType  string  `json:"sensor_type"`
	Description string  `json:"description"`
}

func main() {
	r := gin.Default()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/temperature", temperatureHandler)
	r.GET("/temperature/:sensorId", temperaturePathHandler)

	port := ":8081"
	r.Run(port)
}

func temperatureHandler(c *gin.Context) {
	location := c.Query("location")
	sensorID := c.Query("sensorId")

	handleTemperatureRequest(c, location, sensorID)
}

func temperaturePathHandler(c *gin.Context) {
	sensorID := c.Param("sensorId")
	location := c.Query("location")

	handleTemperatureRequest(c, location, sensorID)
}

func handleTemperatureRequest(c *gin.Context, location, sensorID string) {
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}

	if location == "Unknown" && sensorID == "0" {
		response := TemperatureResponse{
			Timestamp: time.Now().Format(time.RFC3339),
			Status:    "Error",
		}

		c.JSON(http.StatusNotFound, response)
	} else {
		temp := -10 + rand.Float64()*50
		temp = float64(int(temp*10)) / 10

		response := TemperatureResponse{
			Value:       temp,
			Unit:        "Celsius",
			Timestamp:   time.Now().Format(time.RFC3339),
			Location:    location,
			Status:      "OK",
			SensorID:    sensorID,
			SensorType:  "Temperature",
			Description: "Description",
		}

		c.JSON(http.StatusOK, response)
	}

}
