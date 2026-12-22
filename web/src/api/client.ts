import { API_BASE } from '../lib/constants'
import type {
  StatusInfo,
  StreamInfo,
  SeverityGroup,
  SeverityHeatmap,
  PatternGroup,
  ClassItem,
  LogSample,
  HeatmapMinuteData,
  SeverityTimePoint,
  InsightsParams,
  WordCount,
} from './types'

/** Filters shared by the log, severity-history and pattern endpoints. */
export interface LogFilters {
  search?: string
  regex?: boolean
  severity?: string
  namespace?: string
  pod?: string
  stream?: string
  host?: string
  service?: string
  deployment?: string
  environment?: string
  cluster?: string
  /** Unix seconds; only entries at or after this time */
  start?: number
}

function filterParams(f?: LogFilters): URLSearchParams {
  const params = new URLSearchParams()
  if (f?.search) params.set('search', f.search)
  if (f?.search && f.regex) params.set('regex', '1')
  if (f?.severity) params.set('severity', f.severity)
  for (const dim of ['namespace', 'pod', 'stream', 'host', 'service', 'deployment', 'environment', 'cluster'] as const) {
    const value = f?.[dim]
    if (value) params.set(dim, value)
  }
  if (f?.start) params.set('start', String(f.start))
  return params
}

async function fetchJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, init)
  if (!res.ok) {
    const body = await res.text()
    throw new Error(`API ${path}: ${res.status} ${body}`)
  }
  return res.json()
}

export function fetchStatus(): Promise<StatusInfo> {
  return fetchJSON('/status')
}

export async function fetchStreams(): Promise<StreamInfo[]> {
  return (await fetchJSON<StreamInfo[] | null>('/streams')) ?? []
}

export async function fetchSeverity(opts?: { groupBy?: string; search?: string }): Promise<SeverityGroup[]> {
  const params = new URLSearchParams()
  if (opts?.groupBy) params.set('group_by', opts.groupBy)
  if (opts?.search) params.set('search', opts.search)
  const q = params.toString()
  return (await fetchJSON<SeverityGroup[] | null>(`/severity${q ? '?' + q : ''}`)) ?? []
}

export async function fetchSeverityHeatmap(groupBy: string): Promise<SeverityHeatmap> {
  return fetchJSON<SeverityHeatmap>(`/severity-heatmap?group_by=${groupBy}`)
}

export async function fetchPatterns(opts?: LogFilters & { groupBy?: string }): Promise<PatternGroup[]> {
  const params = filterParams(opts)
  if (opts?.groupBy) params.set('group_by', opts.groupBy)
  const q = params.toString()
  return (await fetchJSON<PatternGroup[] | null>(`/patterns${q ? '?' + q : ''}`)) ?? []
}

export async function fetchClasses(): Promise<ClassItem[]> {
  return (await fetchJSON<ClassItem[] | null>('/classes')) ?? []
}

export async function fetchLogs(opts?: LogFilters & { limit?: number }): Promise<LogSample[]> {
  const params = filterParams(opts)
  if (opts?.limit) params.set('limit', String(opts.limit))
  const q = params.toString()
  return (await fetchJSON<LogSample[] | null>(`/logs${q ? '?' + q : ''}`)) ?? []
}

export async function fetchHeatmap(): Promise<HeatmapMinuteData[]> {
  return (await fetchJSON<HeatmapMinuteData[] | null>('/heatmap')) ?? []
}

export function fetchAnomalies(): Promise<{ report: string }> {
  return fetchJSON('/anomalies')
}

export function fetchSummary(): Promise<{ summary: string }> {
  return fetchJSON('/summary', { method: 'POST' })
}

export async function fetchSeverityHistory(opts?: LogFilters): Promise<SeverityTimePoint[]> {
  const q = filterParams(opts).toString()
  return (await fetchJSON<SeverityTimePoint[] | null>(`/severity-history${q ? '?' + q : ''}`)) ?? []
}

export async function fetchInsightsParams(): Promise<InsightsParams> {
  const data = await fetchJSON<InsightsParams | null>('/insights-params')
  return data ?? { total_logs: 0 }
}

export async function fetchTopAttributes(limit = 20): Promise<import('./types').AttributeEntry[]> {
  return (await fetchJSON<import('./types').AttributeEntry[] | null>(`/top-attributes?limit=${limit}`)) ?? []
}

export async function fetchWords(limit = 20): Promise<WordCount[]> {
  return (await fetchJSON<WordCount[] | null>(`/words?limit=${limit}`)) ?? []
}

export function fetchReleases(): Promise<import('./types').ReleasesResponse> {
  return fetchJSON('/releases')
}
