import json
import logging
from typing import List, Optional

from aio_pika import DeliveryMode, ExchangeType, Message
from pydantic import BaseModel

logger = logging.getLogger(__name__)


class BookCreatedEvent(BaseModel):
    book_id: int
    isbn: str
    created_at: str


class BookMetadataFetchedEvent(BaseModel):
    book_id: int
    isbn: str
    title: str
    total_pages: int
    author: Optional[str] = None
    publisher: Optional[str] = None
    cover_url: Optional[str] = None
    success: bool = True
    error: Optional[str] = None


class AudiobookChapter(BaseModel):
    title: str
    start_sec: int
    length_sec: int


class AudiobookCreatedEvent(BaseModel):
    audiobook_id: int
    asin: str
    created_at: str


class AudiobookMetadataFetchedEvent(BaseModel):
    audiobook_id: int
    asin: str
    title: Optional[str] = None
    author: Optional[str] = None
    narrator: Optional[str] = None
    cover_url: Optional[str] = None
    runtime_length_sec: int = 0
    chapters: List[AudiobookChapter] = []
    success: bool = True
    error: Optional[str] = None


class EventPublisher:
    def __init__(self, connection, exchange_name: str):
        self.connection = connection
        self.exchange_name = exchange_name
        self.channel = None
        self.exchange = None

    async def setup(self):
        self.channel = await self.connection.channel()
        self.exchange = await self.channel.declare_exchange(
            self.exchange_name,
            ExchangeType.TOPIC,
            durable=True,
        )

    async def publish(self, routing_key: str, event: BaseModel):
        if self.exchange is None:
            raise RuntimeError("EventPublisher.setup() must be called before publishing")

        body = json.dumps(event.model_dump()).encode()
        message = Message(
            body,
            delivery_mode=DeliveryMode.PERSISTENT,
            content_type="application/json",
        )
        await self.exchange.publish(message, routing_key=routing_key)
        logger.info("Published event %s", routing_key)

    async def close(self):
        if self.channel:
            await self.channel.close()
