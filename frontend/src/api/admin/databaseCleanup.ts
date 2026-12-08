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

export async function cleanDatabaseBatch(table: string, before: string): Promise<number> {
  const { data } = await apiClient.post<{ deleted: number }>('/admin/database-cleanup', { table, before })
  return data.deleted
}
