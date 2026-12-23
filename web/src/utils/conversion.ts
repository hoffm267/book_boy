/**
 * Client-side mirror of Book Boy's symmetric conversion math for instant live previews.
 * The Go API remains the authoritative source of truth on save.
 */

export function parseHMSToSeconds(hms: string | null | undefined): number {
  if (!hms) return 0
  const parts = hms.trim().split(':').map(Number)
  if (parts.some((n) => Number.isNaN(n) || n < 0)) return 0
  if (parts.length === 3) {
    return parts[0] * 3600 + parts[1] * 60 + parts[2]
  }
  if (parts.length === 2) {
    return parts[0] * 3600 + parts[1] * 60
  }
  return 0
}

export function formatSecondsToHMS(totalSeconds: number): string {
  const clamped = Math.max(0, Math.round(totalSeconds))
  const h = Math.floor(clamped / 3600)
  const m = Math.floor((clamped % 3600) / 60)
  const s = clamped % 60
  return [h, m, s].map((v) => String(v).padStart(2, '0')).join(':')
}

export function pageToTimestamp(page: number, totalPages: number, totalLengthHMS: string): string | null {
  const totalSecs = parseHMSToSeconds(totalLengthHMS)
  if (totalPages <= 0 || totalSecs <= 0) return null
  const clamped = Math.min(Math.max(page, 1), totalPages)
  if (totalPages === 1) return formatSecondsToHMS(totalSecs)
  const prop = (clamped - 1) / (totalPages - 1)
  return formatSecondsToHMS(prop * totalSecs)
}

export function timestampToPage(timeHMS: string, totalPages: number, totalLengthHMS: string): number | null {
  const totalSecs = parseHMSToSeconds(totalLengthHMS)
  if (totalPages <= 0 || totalSecs <= 0) return null
  const currentSecs = Math.min(Math.max(parseHMSToSeconds(timeHMS), 0), totalSecs)
  if (totalPages === 1) return 1
  const page = Math.round((currentSecs / totalSecs) * (totalPages - 1) + 1)
  return Math.min(Math.max(page, 1), totalPages)
}

export function sanitizeISBN(raw: string): string {
  return raw.replace(/[^0-9xX]/g, '').toUpperCase()
}

export interface ChapterMatch {
  index: number
  title: string
  offsetHMS: string
  startSec: number
}

export function findChapterAtTime(
  chapters: { title: string; start_sec: number; length_sec: number }[] | undefined,
  timeHMS: string | null | undefined
): ChapterMatch | null {
  if (!chapters || chapters.length === 0 || !timeHMS) return null
  const secs = parseHMSToSeconds(timeHMS)
  let matchedIndex = 0
  for (let i = 0; i < chapters.length; i++) {
    if (secs >= chapters[i].start_sec) {
      matchedIndex = i
    } else {
      break
    }
  }
  const ch = chapters[matchedIndex]
  const offset = Math.max(0, secs - ch.start_sec)
  return {
    index: matchedIndex,
    title: ch.title,
    offsetHMS: formatSecondsToHMS(offset),
    startSec: ch.start_sec,
  }
}

export function formatRuntimeMinutes(mins: number): string {
  if (mins <= 0) return ''
  const h = Math.floor(mins / 60)
  const m = mins % 60
  return h > 0 ? `${h}h ${m}m` : `${m}m`
}
