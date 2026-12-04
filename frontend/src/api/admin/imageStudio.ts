import { apiClient } from '../client'
import type { PaginatedResponse } from '@/types'

export interface ImageStudioAsset {
  asset_id: string
  mime_type: string
  label?: string
  size_bytes: number
  local_key: string
  remote_url?: string
  revised_prompt?: string
  url: string
}

export interface ImageStudioPreset {
  id: number
  user_id: number
  name: string
  asset_id: string
  mime_type: string
  size_bytes: number
  local_key: string
  remote_url?: string
  url: string
  created_at: string
  updated_at: string
}

export interface ImageStudioCreatePresetRequest {
  name?: string
  data_url?: string
  local_key?: string
}

export interface ImageStudioSession {
  id: number
  user_id: number
  title: string
  route_mode: 'group' | 'account'
  group_id?: number
  account_id?: number
  model: string
  aspect_ratio: string
  image_size: string
  image_count: number
  multi_turn: boolean
  turn_count: number
  running_count?: number
  last_model?: string
  cover_url?: string
  created_at: string
  updated_at: string
}

export interface ImageStudioTurn {
  id: number
  session_id: number
  user_id: number
  prompt: string
  model: string
  upstream_model?: string
  route_mode: 'group' | 'account'
  group_id?: number
  group_name?: string
  account_id?: number
  account_name?: string
  platform?: string
  aspect_ratio: string
  image_size: string
  requested_count: number
  status: 'running' | 'succeeded' | 'failed'
  response_text?: string
  error_message?: string
  latency_ms: number
  reference_assets: ImageStudioAsset[]
  output_assets: ImageStudioAsset[]
  created_at: string
}

export interface ImageStudioSessionDetail {
  session: ImageStudioSession
  turns: ImageStudioTurn[]
}

export interface ImageStudioGalleryItem {
  asset: ImageStudioAsset
  turn_id: number
  session_id: number
  session_title: string
  prompt: string
  model: string
  upstream_model?: string
  route_mode: 'group' | 'account'
  group_name?: string
  account_name?: string
  platform?: string
  aspect_ratio: string
  image_size: string
  latency_ms: number
  created_at: string
}

export interface ImageStudioCatalogGroup {
  id: number
  name: string
  platform: string
  allow_image_generation: boolean
  account_count: number
  models: string[]
}

export interface ImageStudioCatalogAccount {
  id: number
  name: string
  platform: string
  type: string
  group_ids: number[]
  models: string[]
}

export interface ImageStudioCatalog {
  groups: ImageStudioCatalogGroup[]
  accounts: ImageStudioCatalogAccount[]
  storage: {
    s3_enabled: boolean
    local_dir: string
  }
}

export interface ImageStudioUploadInput {
  label: string
  data_url: string
}

export interface ImageStudioGenerateRequest {
  session_id?: number
  prompt: string
  route_mode: 'group' | 'account'
  group_id?: number | null
  account_id?: number | null
  model: string
  aspect_ratio: string
  image_size: string
  input_fidelity?: 'auto' | 'low' | 'high'
  count: number
  multi_turn: boolean
  reference_asset_keys?: string[]
  reference_uploads?: ImageStudioUploadInput[]
}

export interface ImageStudioGenerateResponse {
  session: ImageStudioSession
  turn: ImageStudioTurn
}

export const imageStudioAPI = {
  async getCatalog(): Promise<ImageStudioCatalog> {
    const { data } = await apiClient.get<ImageStudioCatalog>('/admin/image-studio/catalog')
    return data
  },

  async listSessions(search = ''): Promise<ImageStudioSession[]> {
    const { data } = await apiClient.get<ImageStudioSession[]>('/admin/image-studio/sessions', {
      params: search ? { search } : undefined
    })
    return data
  },

  async createSession(payload: Partial<ImageStudioSession> = {}): Promise<ImageStudioSession> {
    const { data } = await apiClient.post<ImageStudioSession>('/admin/image-studio/sessions', payload)
    return data
  },

  async getSessionDetail(id: number): Promise<ImageStudioSessionDetail> {
    const { data } = await apiClient.get<ImageStudioSessionDetail>(`/admin/image-studio/sessions/${id}`)
    return data
  },

  async updateSession(id: number, payload: { title?: string; multi_turn?: boolean }): Promise<ImageStudioSession> {
    const { data } = await apiClient.patch<ImageStudioSession>(`/admin/image-studio/sessions/${id}`, payload)
    return data
  },

  async deleteSession(id: number): Promise<void> {
    await apiClient.delete(`/admin/image-studio/sessions/${id}`)
  },

  async getTurn(id: number): Promise<ImageStudioTurn> {
    const { data } = await apiClient.get<ImageStudioTurn>(`/admin/image-studio/turns/${id}`)
    return data
  },

  async cancelTurn(id: number): Promise<ImageStudioTurn> {
    const { data } = await apiClient.post<ImageStudioTurn>(`/admin/image-studio/turns/${id}/cancel`)
    return data
  },

  async deleteTurn(id: number): Promise<void> {
    await apiClient.delete(`/admin/image-studio/turns/${id}`)
  },

  async listGallery(page = 1, pageSize = 36, search = ''): Promise<PaginatedResponse<ImageStudioGalleryItem>> {
    const { data } = await apiClient.get<PaginatedResponse<ImageStudioGalleryItem>>('/admin/image-studio/gallery', {
      params: { page, page_size: pageSize, ...(search ? { search } : {}) }
    })
    return data
  },

  async listPresets(): Promise<ImageStudioPreset[]> {
    const { data } = await apiClient.get<ImageStudioPreset[]>('/admin/image-studio/presets')
    return data
  },

  async createPreset(payload: ImageStudioCreatePresetRequest): Promise<ImageStudioPreset> {
    const { data } = await apiClient.post<ImageStudioPreset>('/admin/image-studio/presets', payload, {
      timeout: 60000
    })
    return data
  },

  async updatePreset(id: number, name: string): Promise<ImageStudioPreset> {
    const { data } = await apiClient.patch<ImageStudioPreset>(`/admin/image-studio/presets/${id}`, { name })
    return data
  },

  async deletePreset(id: number): Promise<void> {
    await apiClient.delete(`/admin/image-studio/presets/${id}`)
  },

  async generate(payload: ImageStudioGenerateRequest): Promise<ImageStudioGenerateResponse> {
    const { data } = await apiClient.post<ImageStudioGenerateResponse>('/admin/image-studio/generate', payload, {
      timeout: 60000
    })
    return data
  }
}
