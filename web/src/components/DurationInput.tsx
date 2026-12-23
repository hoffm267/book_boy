import { formatSecondsToHMS, parseHMSToSeconds } from '../utils/conversion'

interface DurationInputProps {
  value: string
  onChange: (hms: string) => void
  maxSeconds?: number
}

export function DurationInput({ value, onChange, maxSeconds }: DurationInputProps) {
  const totalSecs = parseHMSToSeconds(value)
  const hours = Math.floor(totalSecs / 3600)
  const minutes = Math.floor((totalSecs % 3600) / 60)
  const seconds = totalSecs % 60

  const emit = (h: number, m: number, s: number) => {
    const safeH = Math.max(0, Number.isNaN(h) ? 0 : h)
    const safeM = Math.min(59, Math.max(0, Number.isNaN(m) ? 0 : m))
    const safeS = Math.min(59, Math.max(0, Number.isNaN(s) ? 0 : s))
    let next = safeH * 3600 + safeM * 60 + safeS
    if (maxSeconds !== undefined && maxSeconds > 0 && next > maxSeconds) {
      next = maxSeconds
    }
    onChange(formatSecondsToHMS(next))
  }

  return (
    <div className="duration-input">
      <label className="duration-field">
        <input
          type="number"
          min={0}
          value={hours}
          onChange={(e) => emit(parseInt(e.target.value, 10), minutes, seconds)}
          aria-label="Hours"
        />
        <span>h</span>
      </label>
      <span className="duration-sep">:</span>
      <label className="duration-field">
        <input
          type="number"
          min={0}
          max={59}
          value={minutes}
          onChange={(e) => emit(hours, parseInt(e.target.value, 10), seconds)}
          aria-label="Minutes"
        />
        <span>m</span>
      </label>
      <span className="duration-sep">:</span>
      <label className="duration-field">
        <input
          type="number"
          min={0}
          max={59}
          value={seconds}
          onChange={(e) => emit(hours, minutes, parseInt(e.target.value, 10))}
          aria-label="Seconds"
        />
        <span>s</span>
      </label>
    </div>
  )
}
