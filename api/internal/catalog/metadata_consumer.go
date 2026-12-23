package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"book_boy/api/internal/platform/events"
	"book_boy/api/internal/platform/httpapi"
	"book_boy/api/internal/platform/sse"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MetadataConsumer struct {
	conn             *amqp.Connection
	bookService      BookService
	audiobookService AudiobookService
	broadcaster      sse.Broadcaster
	channel          *amqp.Channel
}

func NewMetadataConsumer(
	conn *amqp.Connection,
	bookSvc BookService,
	audiobookSvc AudiobookService,
	broadcaster sse.Broadcaster,
) *MetadataConsumer {
	return &MetadataConsumer{
		conn:             conn,
		bookService:      bookSvc,
		audiobookService: audiobookSvc,
		broadcaster:      broadcaster,
	}
}

func (c *MetadataConsumer) Start() error {
	ch, err := c.conn.Channel()
	if err != nil {
		return fmt.Errorf("open consumer channel: %w", err)
	}
	c.channel = ch

	queue, err := events.DeclareQueueWithDLQ(
		ch,
		events.BookEventsExchange,
		"api_metadata_results_v2",
		"book.metadata_fetched",
	)
	if err != nil {
		_ = ch.Close()
		return err
	}

	if err := ch.QueueBind(queue.Name, "audiobook.metadata_fetched", events.BookEventsExchange, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("bind audiobook.metadata_fetched: %w", err)
	}

	msgs, err := ch.Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("consume %s: %w", queue.Name, err)
	}

	log.Println("Metadata event consumer started, waiting for book & audiobook metadata events...")

	go func() {
		for msg := range msgs {
			requeue, err := c.handleMessage(msg.RoutingKey, msg.Body)
			if err != nil {
				log.Printf("Metadata event handling error (key=%s requeue=%v): %v", msg.RoutingKey, requeue, err)
				_ = msg.Nack(false, requeue)
			} else {
				_ = msg.Ack(false)
			}
		}
	}()

	return nil
}

func (c *MetadataConsumer) Close() error {
	if c.channel != nil {
		return c.channel.Close()
	}
	return nil
}

// handleMessage returns (requeue, error). Malformed payloads and missing entities are
// dead-lettered (requeue=false) instead of looping forever.
func (c *MetadataConsumer) handleMessage(routingKey string, body []byte) (bool, error) {
	switch routingKey {
	case "audiobook.metadata_fetched":
		return c.handleAudiobookMetadata(body)
	default:
		return c.handleBookMetadata(body)
	}
}

func (c *MetadataConsumer) handleBookMetadata(body []byte) (bool, error) {
	var event BookMetadataFetchedEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return false, fmt.Errorf("unmarshal book.metadata_fetched: %w", err)
	}

	book, err := c.bookService.ApplyMetadata(event)
	if err != nil {
		if errors.Is(err, httpapi.ErrNotFound) {
			return false, err
		}
		return true, err
	}

	if c.broadcaster != nil {
		c.broadcaster.Broadcast("book.metadata_fetched", book)
	}

	return false, nil
}

func (c *MetadataConsumer) handleAudiobookMetadata(body []byte) (bool, error) {
	var event AudiobookMetadataFetchedEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return false, fmt.Errorf("unmarshal audiobook.metadata_fetched: %w", err)
	}
	if c.audiobookService == nil {
		return false, nil
	}

	audiobook, err := c.audiobookService.ApplyMetadata(event)
	if err != nil {
		if errors.Is(err, httpapi.ErrNotFound) {
			return false, err
		}
		return true, err
	}

	if c.broadcaster != nil && event.Success {
		c.broadcaster.Broadcast("audiobook.metadata_fetched", audiobook)
	}

	return false, nil
}
