import json
import unittest
from unittest.mock import AsyncMock, patch

import consumer
from events import AudiobookMetadataFetchedEvent, BookMetadataFetchedEvent, EventPublisher


class FakeMessageContext:
    async def __aenter__(self):
        return self

    async def __aexit__(self, exc_type, exc, tb):
        return False


class FakeMessage:
    def __init__(self, body: bytes, routing_key: str = "book.created"):
        self.body = body
        self.routing_key = routing_key

    def process(self, requeue: bool = False):
        return FakeMessageContext()


class FakePublisher:
    def __init__(self):
        self.published = []

    async def publish(self, routing_key: str, event):
        self.published.append((routing_key, event))


class TestMetadataConsumer(unittest.IsolatedAsyncioTestCase):
    async def test_openlibrary_hit_skips_google_fallback(self):
        ol_data = {
            "title": "Dune",
            "total_pages": 688,
            "author": "Frank Herbert",
            "publisher": "Ace",
            "cover_url": "https://covers.openlibrary.org/b/id/1-M.jpg",
        }
        with patch.object(consumer, "fetch_openlibrary_metadata", AsyncMock(return_value=ol_data)) as ol_mock, \
             patch.object(consumer, "fetch_google_books_metadata", AsyncMock()) as gb_mock:
            result = await consumer.fetch_metadata_from_isbn("9780143127550")

        ol_mock.assert_awaited_once()
        gb_mock.assert_not_awaited()
        self.assertEqual(result["title"], "Dune")
        self.assertEqual(result["author"], "Frank Herbert")

    async def test_google_books_fills_missing_fields(self):
        ol_partial = {"title": "Dune", "total_pages": 0, "author": None, "cover_url": None}
        gb_data = {
            "title": "Dune",
            "total_pages": 688,
            "author": "Frank Herbert",
            "publisher": "Ace",
            "cover_url": "https://books.google.com/dune.jpg",
        }
        with patch.object(consumer, "fetch_openlibrary_metadata", AsyncMock(return_value=ol_partial)), \
             patch.object(consumer, "fetch_google_books_metadata", AsyncMock(return_value=gb_data)):
            result = await consumer.fetch_metadata_from_isbn("9780143127550")

        self.assertEqual(result["total_pages"], 688)
        self.assertEqual(result["author"], "Frank Herbert")
        self.assertEqual(result["cover_url"], "https://books.google.com/dune.jpg")

    async def test_process_book_created_publishes_success(self):
        publisher = FakePublisher()
        msg = FakeMessage(
            json.dumps({
                "book_id": 42,
                "isbn": "9780143127550",
                "created_at": "2026-01-01T00:00:00Z",
            }).encode(),
            routing_key="book.created",
        )

        with patch.object(consumer, "fetch_metadata_from_isbn", AsyncMock(return_value={
            "title": "Dune",
            "total_pages": 688,
            "author": "Frank Herbert",
            "cover_url": "https://covers.openlibrary.org/b/isbn/9780143127550-M.jpg",
        })):
            await consumer.process_message(msg, publisher)

        self.assertEqual(len(publisher.published), 1)
        key, event = publisher.published[0]
        self.assertEqual(key, "book.metadata_fetched")
        self.assertIsInstance(event, BookMetadataFetchedEvent)
        self.assertTrue(event.success)
        self.assertEqual(event.author, "Frank Herbert")

    async def test_process_audiobook_created_publishes_chapters(self):
        publisher = FakePublisher()
        msg = FakeMessage(
            json.dumps({
                "audiobook_id": 7,
                "asin": "B0092FI0ZB",
                "created_at": "2026-01-01T00:00:00Z",
            }).encode(),
            routing_key="audiobook.created",
        )

        with patch.object(consumer, "fetch_audiobook_metadata_from_asin", AsyncMock(return_value={
            "title": "The Fellowship of the Ring",
            "author": "J.R.R. Tolkien",
            "narrator": "Rob Inglis",
            "cover_url": "https://m.media-amazon.com/images/I/lotr.jpg",
            "runtime_length_sec": 66420,
            "chapters": [
                {"title": "Prologue", "start_sec": 0, "length_sec": 1800},
                {"title": "Chapter 1: A Long-expected Party", "start_sec": 1800, "length_sec": 3200},
            ],
        })):
            await consumer.process_message(msg, publisher)

        self.assertEqual(len(publisher.published), 1)
        key, event = publisher.published[0]
        self.assertEqual(key, "audiobook.metadata_fetched")
        self.assertIsInstance(event, AudiobookMetadataFetchedEvent)
        self.assertTrue(event.success)
        self.assertEqual(event.narrator, "Rob Inglis")
        self.assertEqual(len(event.chapters), 2)
        self.assertEqual(event.chapters[1].title, "Chapter 1: A Long-expected Party")

    async def test_process_message_publishes_failure_on_miss(self):
        publisher = FakePublisher()
        msg = FakeMessage(json.dumps({
            "book_id": 99,
            "isbn": "0000000000",
            "created_at": "2026-01-01T00:00:00Z",
        }).encode())

        with patch.object(consumer, "fetch_metadata_from_isbn", AsyncMock(return_value={})):
            await consumer.process_message(msg, publisher)

        self.assertEqual(len(publisher.published), 1)
        _, event = publisher.published[0]
        self.assertFalse(event.success)

    async def test_process_message_drops_malformed_json(self):
        publisher = FakePublisher()
        msg = FakeMessage(b"{not valid json")
        await consumer.process_message(msg, publisher)
        self.assertEqual(len(publisher.published), 0)

    async def test_publisher_raises_if_uninitialized(self):
        pub = EventPublisher(connection=None, exchange_name="book_events")
        event = BookMetadataFetchedEvent(book_id=1, isbn="123", title="T", total_pages=10)
        with self.assertRaises(RuntimeError):
            await pub.publish("book.metadata_fetched", event)


if __name__ == "__main__":
    unittest.main()
