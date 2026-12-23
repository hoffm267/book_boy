import asyncio
import json
import logging
import os

from aio_pika import ExchangeType, connect_robust
from pydantic import ValidationError

from events import (
    AudiobookChapter,
    AudiobookCreatedEvent,
    AudiobookMetadataFetchedEvent,
    BookCreatedEvent,
    BookMetadataFetchedEvent,
    EventPublisher,
)
from providers import (
    fetch_audnexus_audiobook,
    fetch_google_books_metadata,
    fetch_openlibrary_metadata,
)

logging.basicConfig(
    level=os.getenv("LOG_LEVEL", "INFO"),
    format="%(asctime)s %(levelname)s [%(name)s] %(message)s",
)
logger = logging.getLogger("metadata_service")

RABBITMQ_URL = os.getenv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/")
EXCHANGE = "book_events"


def _merge_metadata(primary: dict, fallback: dict) -> dict:
    return {
        "title": primary.get("title") or fallback.get("title") or "",
        "total_pages": primary.get("total_pages") or fallback.get("total_pages") or 0,
        "author": primary.get("author") or fallback.get("author"),
        "publisher": primary.get("publisher") or fallback.get("publisher"),
        "cover_url": primary.get("cover_url") or fallback.get("cover_url"),
    }


async def fetch_metadata_from_isbn(isbn: str) -> dict:
    """Fetch book metadata from OpenLibrary, falling back to Google Books for missing fields."""
    primary = await fetch_openlibrary_metadata(isbn)

    needs_fallback = (
        not primary.get("title")
        or not primary.get("total_pages")
        or not primary.get("author")
        or not primary.get("cover_url")
    )
    if not needs_fallback:
        return primary

    fallback = await fetch_google_books_metadata(isbn)
    return _merge_metadata(primary, fallback)


async def fetch_audiobook_metadata_from_asin(asin: str) -> dict:
    """Fetch audiobook metadata and chapters via Audnexus."""
    return await fetch_audnexus_audiobook(asin)


async def _handle_book_created(data: dict, publisher: EventPublisher):
    event = BookCreatedEvent.model_validate(data)
    logger.info("Processing book_id=%s isbn=%s", event.book_id, event.isbn)
    metadata = await fetch_metadata_from_isbn(event.isbn)

    if metadata.get("title"):
        result = BookMetadataFetchedEvent(
            book_id=event.book_id,
            isbn=event.isbn,
            title=metadata["title"],
            total_pages=int(metadata.get("total_pages") or 0),
            author=metadata.get("author"),
            publisher=metadata.get("publisher"),
            cover_url=metadata.get("cover_url"),
            success=True,
        )
    else:
        result = BookMetadataFetchedEvent(
            book_id=event.book_id,
            isbn=event.isbn,
            title="",
            total_pages=0,
            success=False,
            error="Failed to fetch metadata from OpenLibrary and Google Books",
        )

    await publisher.publish("book.metadata_fetched", result)


async def _handle_audiobook_created(data: dict, publisher: EventPublisher):
    event = AudiobookCreatedEvent.model_validate(data)
    logger.info("Processing audiobook_id=%s asin=%s", event.audiobook_id, event.asin)
    metadata = await fetch_audiobook_metadata_from_asin(event.asin)

    chapters = [AudiobookChapter(**ch) for ch in (metadata.get("chapters") or [])]
    has_data = bool(chapters or metadata.get("runtime_length_sec") or metadata.get("narrator"))

    if has_data:
        result = AudiobookMetadataFetchedEvent(
            audiobook_id=event.audiobook_id,
            asin=event.asin,
            title=metadata.get("title"),
            author=metadata.get("author"),
            narrator=metadata.get("narrator"),
            cover_url=metadata.get("cover_url"),
            runtime_length_sec=int(metadata.get("runtime_length_sec") or 0),
            chapters=chapters,
            success=True,
        )
    else:
        result = AudiobookMetadataFetchedEvent(
            audiobook_id=event.audiobook_id,
            asin=event.asin,
            success=False,
            error="Failed to fetch audiobook metadata from Audnexus",
        )

    await publisher.publish("audiobook.metadata_fetched", result)


async def process_message(message, publisher: EventPublisher):
    """Route book.created and audiobook.created events to their respective enrichers."""
    async with message.process(requeue=False):
        try:
            data = json.loads(message.body)
        except json.JSONDecodeError as e:
            logger.error("Dropping malformed JSON payload: %s", e)
            return

        routing_key = getattr(message, "routing_key", None) or (
            "audiobook.created" if "audiobook_id" in data else "book.created"
        )

        try:
            if routing_key == "audiobook.created":
                await _handle_audiobook_created(data, publisher)
            else:
                await _handle_book_created(data, publisher)
        except ValidationError as e:
            logger.error("Dropping invalid %s payload: %s", routing_key, e)


async def main():
    logger.info("Metadata service consumer starting...")

    max_retries = 10
    retry_delay = 2
    connection = None

    for attempt in range(max_retries):
        try:
            connection = await connect_robust(RABBITMQ_URL)
            break
        except Exception as e:
            if attempt < max_retries - 1:
                logger.warning(
                    "Failed to connect to RabbitMQ (attempt %d/%d): %s",
                    attempt + 1,
                    max_retries,
                    e,
                )
                await asyncio.sleep(retry_delay)
                retry_delay = min(retry_delay * 2, 30)
            else:
                raise

    publisher = EventPublisher(connection, EXCHANGE)
    await publisher.setup()

    channel = await connection.channel()
    await channel.set_qos(prefetch_count=1)

    exchange = await channel.declare_exchange(
        EXCHANGE,
        ExchangeType.TOPIC,
        durable=True,
    )

    queue = await channel.declare_queue("metadata_service_jobs", durable=True)
    await queue.bind(exchange, routing_key="book.created")
    await queue.bind(exchange, routing_key="audiobook.created")

    logger.info("Metadata service consumer started, waiting for book.created & audiobook.created events...")

    async with queue.iterator() as queue_iter:
        async for message in queue_iter:
            await process_message(message, publisher)


if __name__ == "__main__":
    asyncio.run(main())
