package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gocv.io/x/gocv"
)

// Device represents an IoT device
type Device struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Properties map[string]interface{} `json:"properties"`
}

// Simulation represents a simulation of IoT devices
type Simulation struct {
	Devices []Device `json:"devices"`
}

func main() {
	// Initialize simulation
	simulation := Simulation{
		Devices: []Device{},
	}

	// Add devices to simulation
	devices := []Device{
		{
			ID:   "device-1",
			Type: "temperature-sensor",
			Properties: map[string]interface{}{
				"temperature": 20.0,
				"humidity":    50.0,
			},
		},
		{
			ID:   "device-2",
			Type: "camera",
			Properties: map[string]interface{}{
				"image": "",
			},
		},
	}

	simulation.Devices = append(simulation.Devices, devices...)

	// Initialize Gin HTTP server
	r := gin.Default()

	// API endpoint to get all devices
	r.GET("/devices", func(c *gin.Context) {
		c.JSON(200, simulation.Devices)
	})

	// API endpoint to get a device by ID
	r.GET("/devices/:id", func(c *gin.Context) {
		id := c.Param("id")
		for _, device := range simulation.Devices {
			if device.ID == id {
				c.JSON(200, device)
				return
			}
		}
		c.JSON(404, gin.H{"error": "device not found"})
	})

	// API endpoint to update a device
	r.PUT("/devices/:id", func(c *gin.Context) {
		id := c.Param("id")
		var device Device
		if err := c.BindJSON(&device); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		for i, d := range simulation.Devices {
			if d.ID == id {
				simulation.Devices[i] = device
				c.JSON(200, device)
				return
			}
		}
		c.JSON(404, gin.H{"error": "device not found"})
	})

	// Start simulation loop
	go simulationLoop(simulation)

	// Start HTTP server
	r.Run(":8080")
}

func simulationLoop(simulation Simulation) {
	rand.Seed(time.Now().UnixNano())
	for {
		// Simulate device data
		for i, device := range simulation.Devices {
			switch device.Type {
			case "temperature-sensor":
				device.Properties["temperature"] = rand.Float64() * 30.0
				device.Properties["humidity"] = rand.Float64() * 100.0
			case "camera":
				// Capture an image using OpenCV
				webcam, err := gocv.OpenCamera(0)
				if err != nil {
					fmt.Println(err)
					return
				}
				defer webcam.Close()
				img := gocv.NewMat()
				webcam.Read(&img)
				device.Properties["image"] = img.ToBytes()
			}
			simulation.Devices[i] = device
		}
		time.Sleep(1 * time.Second)
	}
}