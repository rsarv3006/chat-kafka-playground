package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/gofiber/fiber/v3"
	"github.com/twmb/franz-go/pkg/kgo"
	"log"
)

func main() {
	// Initialize a new Fiber app
	app := fiber.New()

	cl, err := createKafkaClient()
	if err != nil {
		panic(err)
	}
	defer cl.Close()
	defer cl.Close()

	app.Post("/text", func(c fiber.Ctx) error {
		produceMessage(cl)
		return c.SendString("Hello, World 👋!")
	})

	log.Fatal(app.Listen(":9999", fiber.ListenConfig{EnablePrefork: true}))

}

func createKafkaClient() (*kgo.Client, error) {
	seeds := []string{"localhost:9092"}
	// One client can both produce and consume!
	// Consuming can either be direct (no consumer group), or through a group. Below, we use a group.
	return kgo.NewClient(
		kgo.SeedBrokers(seeds...),
	)
}

func produceMessage(cl *kgo.Client) {
	ctx := context.Background()

	// 1.) Producing a message
	// All record production goes through Produce, and the callback can be used
	// to allow for synchronous or asynchronous production.
	var wg sync.WaitGroup
	wg.Add(1)
	record := &kgo.Record{Topic: "my-topic", Value: []byte("bar")}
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
