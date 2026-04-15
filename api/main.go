package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/go-fuego/fuego"
	"github.com/twmb/franz-go/pkg/kgo"
)

type MyInput struct {
	Name string `json:"name" validate:"required"`
}

type MyOutput struct {
	Message string `json:"message"`
}

func main() {
	s := fuego.NewServer()

	fuego.Post(s, "/text", myController)

	s.Run()
}

func myController(c fuego.ContextWithBody[MyInput]) (*MyOutput, error) {
	body, err := c.Body()
	if err != nil {
		return nil, err
	}

	produceMessage()

	return &MyOutput{Message: "Hello, " + body.Name}, nil
}

func produceMessage() {
	seeds := []string{"localhost:9092"}
	// One client can both produce and consume!
	// Consuming can either be direct (no consumer group), or through a group. Below, we use a group.
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(seeds...),
		kgo.ConsumerGroup("my-group"),
		kgo.ConsumeTopics("my-topic"),
	)
	if err != nil {
		panic(err)
	}
	defer cl.Close()

	ctx := context.Background()

	// 1.) Producing a message
	// All record production goes through Produce, and the callback can be used
	// to allow for synchronous or asynchronous production.
	var wg sync.WaitGroup
	wg.Add(1)
	record := &kgo.Record{Topic: "foo", Value: []byte("bar")}
	cl.Produce(ctx, record, func(_ *kgo.Record, err error) {
		defer wg.Done()
		if err != nil {
			fmt.Printf("record had a produce error: %v\n", err)
		}

	})
	wg.Wait()

	// Alternatively, ProduceSync exists to synchronously produce a batch of records.
	// if err := cl.ProduceSync(ctx, record).FirstErr(); err != nil {
	// fmt.Printf("record had a produce error while synchronously producing: %v\n", err)
	// }
}
