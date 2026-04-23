package main

import (
	"api/kafka"
	"api/model"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

func main() {
	app := fiber.New()

	cl, err := kafka.CreateKafkaClient()
	if err != nil {
		panic(fmt.Sprintf("failed to create kafka client: %v", err))
	}
	defer cl.Close()

	app.Post("/intake", func(c fiber.Ctx) error {
		patientIntakeReq := new(model.PatientIntakeRequest)
		if err := c.Bind().All(patientIntakeReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "invalid json",
				Details: err.Error(),
			})
		}

		if err := model.ValidatePatientIntakeRequest(*patientIntakeReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error:   "validation failed",
				Details: err.Error(),
			})
		}

		eventID := generateEventID()
		record, err := kafka.ProduceMessage(cl, *patientIntakeReq, eventID)
		if err != nil {
			log.Printf("produce error: %v", err)
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error:   "kafka produce failed",
				Details: err.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(model.PatientIntakeResponse{
			EventID:   eventID,
			Status:    "accepted",
			Topic:     record.Topic,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	})

	log.Fatal(app.Listen(":9999", fiber.ListenConfig{EnablePrefork: true}))
}

func generateEventID() string {
	return fmt.Sprintf("evt-%d", time.Now().UnixNano())
}
