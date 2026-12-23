import logging
from typing import Optional

import httpx

logger = logging.getLogger(__name__)


async def _fetch_author_name(client: httpx.AsyncClient, author_key: str) -> Optional[str]:
    try:
        resp = await client.get(f"https://openlibrary.org{author_key}.json", timeout=5.0)
        resp.raise_for_status()
        name = resp.json().get("name")
        return name.strip() if isinstance(name, str) and name.strip() else None
    except (httpx.HTTPError, ValueError):
        return None


async def fetch_openlibrary_metadata(isbn: str, client: Optional[httpx.AsyncClient] = None) -> dict:
    """Fetch book metadata (title, pages, author, publisher, cover) from OpenLibrary."""
    owns_client = client is None
    if owns_client:
        client = httpx.AsyncClient(follow_redirects=True)

    try:
        response = await client.get(
            f"https://openlibrary.org/isbn/{isbn}.json",
            timeout=10.0,
        )
        response.raise_for_status()
        data = response.json()

        publisher = None
        publishers = data.get("publishers")
        if isinstance(publishers, list) and publishers:
            publisher = publishers[0]

        author = None
        authors = data.get("authors")
        if isinstance(authors, list) and authors and isinstance(authors[0], dict) and authors[0].get("key"):
            author = await _fetch_author_name(client, authors[0]["key"])
        if not author and isinstance(data.get("by_statement"), str):
            author = data["by_statement"].strip().rstrip(".") or None

        cover_url = None
        covers = data.get("covers")
        if isinstance(covers, list) and covers and isinstance(covers[0], int) and covers[0] > 0:
            cover_url = f"https://covers.openlibrary.org/b/id/{covers[0]}-M.jpg"
        elif data.get("title"):
            cover_url = f"https://covers.openlibrary.org/b/isbn/{isbn}-M.jpg"

        return {
            "title": (data.get("title") or "").strip(),
            "total_pages": int(data.get("number_of_pages") or 0),
            "author": author,
            "publisher": publisher,
            "cover_url": cover_url,
        }
    except httpx.HTTPStatusError as e:
        logger.warning("OpenLibrary HTTP %s for ISBN %s", e.response.status_code, isbn)
        return {}
    except (httpx.RequestError, ValueError) as e:
        logger.warning("OpenLibrary request error for ISBN %s: %s", isbn, e)
        return {}
    finally:
        if owns_client:
            await client.aclose()
