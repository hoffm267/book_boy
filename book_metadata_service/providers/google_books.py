import logging
from typing import Optional

import httpx

logger = logging.getLogger(__name__)


async def fetch_google_books_metadata(isbn: str, client: Optional[httpx.AsyncClient] = None) -> dict:
    """Fallback metadata lookup via Google Books API when OpenLibrary is missing fields."""
    owns_client = client is None
    if owns_client:
        client = httpx.AsyncClient(follow_redirects=True)

    try:
        response = await client.get(
            "https://www.googleapis.com/books/v1/volumes",
            params={"q": f"isbn:{isbn}"},
            timeout=10.0,
        )
        response.raise_for_status()
        payload = response.json()
        items = payload.get("items") or []
        if not items:
            return {}

        info = items[0].get("volumeInfo") or {}
        authors = info.get("authors") or []
        image_links = info.get("imageLinks") or {}
        cover_url = image_links.get("thumbnail") or image_links.get("smallThumbnail")
        if isinstance(cover_url, str) and cover_url.startswith("http://"):
            cover_url = "https://" + cover_url[len("http://"):]

        return {
            "title": (info.get("title") or "").strip(),
            "total_pages": int(info.get("pageCount") or 0),
            "author": authors[0] if authors else None,
            "publisher": info.get("publisher"),
            "cover_url": cover_url,
        }
    except httpx.HTTPStatusError as e:
        logger.warning("Google Books HTTP %s for ISBN %s", e.response.status_code, isbn)
        return {}
    except (httpx.RequestError, ValueError) as e:
        logger.warning("Google Books request error for ISBN %s: %s", isbn, e)
        return {}
    finally:
        if owns_client:
            await client.aclose()
