package model

import (
	"fmt"
)

type PatientIntakeRequest struct {
	PatientID      string   `json:"patientId" validate:"required"`
	FirstName      string   `json:"firstName" validate:"required"`
	LastName       string   `json:"lastName" validate:"required"`
	DateOfBirth    string   `json:"dateOfBirth" validate:"required"`
	Gender         string   `json:"gender" validate:"oneof=m f other"`
	ReasonForVisit string   `json:"reasonForVisit" validate:"required"`
	Symptoms       []string `json:"symptoms"`
	Allergies      []string `json:"allergies"`
	Medications    []string `json:"medications"`
	Source         string   `json:"source" validate:"oneof=online scan portal"`
}

type PatientIntakeKafkaValue struct {
	Intake    PatientIntakeRequest `json:"intake"`
	EventID   string               `json:"eventId"`
	Timestamp string               `json:"timestamp"`
}

type PatientIntakeResponse struct {
	EventID   string `json:"eventId"`
	Status    string `json:"status"`
	Topic     string `json:"topic"`
	Timestamp string `json:"timestamp"`
}

func ValidatePatientIntakeRequest(req PatientIntakeRequest) error {
	if req.PatientID == "" {
		return fmt.Errorf("patientId is required")
	}
	if req.FirstName == "" {
		return fmt.Errorf("firstName is required")
	}
	if req.LastName == "" {
		return fmt.Errorf("lastName is required")
	}
	if req.DateOfBirth == "" {
		return fmt.Errorf("dateOfBirth is required")
	}
	if req.ReasonForVisit == "" {
		return fmt.Errorf("reasonForVisit is required")
	}
	return nil
}
