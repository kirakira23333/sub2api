import { apiClient } from '../client'

export interface DatabaseTableUsage {
  name: string
  bytes: number
  cleanable: boolean
}

export interface DatabaseUsage {
  total_bytes: number
  cleanable_bytes: number
  tables: DatabaseTableUsage[]
}

export async function getDatabaseUsage(): Promise<DatabaseUsage> {
  return (await apiClient.get<DatabaseUsage>('/admin/database-cleanup')).data
}

export type CleanupMode = 'all' | 'seven_days'

export async function cleanDatabase(tables: string[], mode: CleanupMode): Promise<number> {
  const { data } = await apiClient.post<{ deleted: number }>('/admin/database-cleanup', { tables, mode })
  return data.deleted
}
