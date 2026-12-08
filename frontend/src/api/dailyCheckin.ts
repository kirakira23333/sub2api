import { apiClient } from './client'

export interface CheckinConfig {
  enabled: boolean
  reward: number
  reset_time: string
  timezone: string
}

export interface CheckinStatus extends CheckinConfig {
  checked_in: boolean
  next_reset: string
}

export async function getCheckinConfig(): Promise<CheckinConfig> {
  return (await apiClient.get<CheckinConfig>('/admin/daily-checkin')).data
}

export async function saveCheckinConfig(config: CheckinConfig): Promise<CheckinConfig> {
  const { reward, reset_time } = config
  return (await apiClient.put<CheckinConfig>('/admin/daily-checkin', { reward, reset_time })).data
}

export async function getCheckinStatus(): Promise<CheckinStatus> {
  return (await apiClient.get<CheckinStatus>('/daily-checkin')).data
}

export async function claimCheckin(): Promise<CheckinStatus> {
  return (await apiClient.post<CheckinStatus>('/daily-checkin')).data
}
