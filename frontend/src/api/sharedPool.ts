import { apiClient } from './client'

export interface SharedPoolAccount {
  id: number
  name: string
  available: boolean
  balance: number | null
}

export interface SharedPoolGroup {
  id: number
  name: string
  account_count: number
  available_count: number
  balance: number | null
  unknown_balance_count: number
  accounts?: SharedPoolAccount[]
}

export interface SharedPoolConfig {
  enabled: boolean
  group_ids: number[]
}

export async function getSharedPool(details = false): Promise<SharedPoolGroup[]> {
  const { data } = await apiClient.get<SharedPoolGroup[]>('/shared-pool', { params: { details } })
  return data
}

export async function getSharedPoolConfig(): Promise<SharedPoolConfig> {
  const { data } = await apiClient.get<SharedPoolConfig>('/admin/shared-pool')
  return data
}

export async function saveSharedPoolConfig(group_ids: number[]): Promise<SharedPoolConfig> {
  const { data } = await apiClient.put<SharedPoolConfig>('/admin/shared-pool', { group_ids })
  return data
}
