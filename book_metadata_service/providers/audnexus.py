import logging
from typing import Optional

import httpx

logger = logging.getLogger(__name__)


async def fetch_audnexus_audiobook(asin: str, client: Optional[httpx.AsyncClient] = None) -> dict:
    """Fetch audiobook metadata and chapter timestamps by ASIN via Audnexus."""
    owns_client = client is None
    if owns_client:
        client = httpx.AsyncClient(follow_redirects=True)

    result = {
        "title": None,
        "author": None,
        "narrator": None,
        "cover_url": None,
        "runtime_length_sec": 0,
        "chapters": [],
    }

    try:
        # 1. Book details (authors, narrators, cover, runtime)
        try:
            book_resp = await client.get(f"https://api.audnex.us/books/{asin}", timeout=10.0)
            if book_resp.status_code == 200:
                data = book_resp.json()
                result["title"] = (data.get("title") or "").strip() or None
                authors = [a.get("name", "").strip() for a in (data.get("authors") or []) if a.get("name")]
                narrators = [n.get("name", "").strip() for n in (data.get("narrators") or []) if n.get("name")]
                if authors:
                    result["author"] = ", ".join(authors)
                if narrators:
                    result["narrator"] = ", ".join(narrators)
                result["cover_url"] = data.get("image") or None
                runtime_min = int(data.get("runtimeLengthMin") or 0)
                if runtime_min > 0:
                    result["runtime_length_sec"] = runtime_min * 60
        except (httpx.HTTPError, ValueError) as e:
            logger.warning("Audnexus book lookup error for ASIN %s: %s", asin, e)

        # 2. Chapter markers & exact second-level runtime
        try:
            chap_resp = await client.get(f"https://api.audnex.us/books/{asin}/chapters", timeout=10.0)
            if chap_resp.status_code == 200:
                chap_data = chap_resp.json()
                runtime_sec = int(chap_data.get("runtimeLengthSec") or 0)
                if runtime_sec > 0:
                    result["runtime_length_sec"] = runtime_sec
                elif chap_data.get("runtimeLengthMs"):
                    result["runtime_length_sec"] = int(chap_data["runtimeLengthMs"]) // 1000

                chapters = []
                for idx, ch in enumerate(chap_data.get("chapters") or [], start=1):
                    title = (ch.get("title") or f"Chapter {idx}").strip()
                    if ch.get("startOffsetSec") is not None:
                        start_sec = int(round(float(ch["startOffsetSec"])))
                    else:
                        start_sec = int(ch.get("startOffsetMs") or 0) // 1000

                    if ch.get("lengthSec") is not None:
                        length_sec = int(round(float(ch["lengthSec"])))
                    else:
                        length_sec = int(ch.get("lengthMs") or 0) // 1000

                    chapters.append({
                        "title": title,
                        "start_sec": max(0, start_sec),
                        "length_sec": max(0, length_sec),
                    })
                result["chapters"] = chapters
        except (httpx.HTTPError, ValueError) as e:
            logger.warning("Audnexus chapter lookup error for ASIN %s: %s", asin, e)

        return result
    finally:
        if owns_client:
            await client.aclose()
