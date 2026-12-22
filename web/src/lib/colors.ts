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

/** Most severe level with at least one log. */
export function worstSeverity(counts: Record<string, number>): string {
  return SEVERITY_ORDER.find((s) => (counts[s] || 0) > 0) ?? 'UNKNOWN'
}
