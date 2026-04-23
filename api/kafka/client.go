package kafka

import (
	"api/model"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	PatientIntakeFormSubmit = "patient.intake.form.submit"
)

func CreateKafkaClient() (*kgo.Client, error) {
	return kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
	)
}

func ProduceMessage(cl *kgo.Client, req model.PatientIntakeRequest, eventID string) (*kgo.Record, error) {
	ctx := context.Background()

	messageValue := new(model.PatientIntakeKafkaValue)
	messageValue.Intake = req
	messageValue.EventID = eventID
	messageValue.Timestamp = time.Now().UTC().Format(time.RFC3339)

	marshalledJson, err := json.Marshal(messageValue)
	if err != nil {
		return nil, err
	}

	record := &kgo.Record{
		Topic: PatientIntakeFormSubmit,
		Key:   []byte(req.PatientID),
		Value: marshalledJson,
	}

	var wg sync.WaitGroup
	wg.Add(1)

	var prodErr error
	cl.Produce(ctx, record, func(r *kgo.Record, err error) {
		defer wg.Done()
		if err != nil {
			prodErr = err
		}
	})

	wg.Wait()
	if prodErr != nil {
		return nil, fmt.Errorf("produce failed: %w", prodErr)
	}

	return record, nil
}
