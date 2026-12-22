// Severity colors matching Dstl8 cloud dashboard
export const SEVERITY_COLORS: Record<string, string> = {
  FATAL: '#b91c1c',
  CRITICAL: '#b91c1c',
  ERROR: '#dc2626',
  WARN: '#f97316',
  WARNING: '#f97316',
  INFO: '#3b82f6',
  DEBUG: '#6b7280',
  TRACE: '#10b981',
  UNKNOWN: '#9ca3af',
}

export const SEVERITY_ORDER = ['FATAL', 'CRITICAL', 'ERROR', 'WARN', 'INFO', 'DEBUG', 'TRACE']

export function severityColor(sev: string): string {
  return SEVERITY_COLORS[sev.toUpperCase()] || SEVERITY_COLORS.UNKNOWN
}

/** Levels a heatmap cell can show. */
export const HEATMAP_LEGEND = [...SEVERITY_ORDER, 'UNKNOWN']

/** Most severe level with at least one log; unrecognised levels rank below TRACE. */
export function worstSeverity(counts: Record<string, number>): string {
  const present = new Set(
    Object.keys(counts)
      .filter((s) => counts[s] > 0)
      .map((s) => s.toUpperCase().replace(/^WARNING$/, 'WARN')),
  )
  return SEVERITY_ORDER.find((s) => present.has(s)) ?? 'UNKNOWN'
}
