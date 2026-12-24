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
  media_type?: 'image' | 'video'
  route_mode: 'group' | 'account'
  group_id?: number
  account_id?: number
  model: string
  aspect_ratio: string
  image_size: string
  duration?: number
  image_count: number
  multi_turn: boolean
  turn_count: number
  running_count?: number
  last_model?: string
  cover_url?: string
  cover_mime_type?: string
  created_at: string
  updated_at: string
}

export interface ImageStudioTurn {
  id: number
  session_id: number
  user_id: number
  media_type?: 'image' | 'video'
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
  duration?: number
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
  media_type?: 'image' | 'video'
  prompt: string
  model: string
  upstream_model?: string
  route_mode: 'group' | 'account'
  group_name?: string
  account_name?: string
  platform?: string
  aspect_ratio: string
  image_size: string
  duration?: number
  latency_ms: number
  created_at: string
}

export interface ImageStudioCatalogGroup {
  id: number
  name: string
  platform: string
  allow_image_generation: boolean
  supports_video?: boolean
  account_count: number
  models: string[]
  video_models?: string[]
}

export interface ImageStudioCatalogAccount {
  id: number
  name: string
  platform: string
  type: string
  supports_video?: boolean
  group_ids: number[]
  models: string[]
  video_models?: string[]
}

export interface ImageStudioCatalog {
  groups: ImageStudioCatalogGroup[]
  accounts: ImageStudioCatalogAccount[]
  storage: {
    s3_enabled: boolean
    local_dir: string
  }
}

export interface ImageStudioGenerateRequest {
  session_id?: number
  media_type?: 'image' | 'video'
  prompt: string
  route_mode: 'group' | 'account'
  group_id?: number | null
  account_id?: number | null
  model: string
  aspect_ratio: string
  image_size: string
  duration?: number
  input_fidelity?: 'auto' | 'low' | 'high'
  count: number
  multi_turn: boolean
  /** Ordered: the first entry is "image 1" to the model. */
  references?: ImageStudioReferenceInput[]
}

export interface ImageStudioReferenceInput {
  asset_key?: string
  label?: string
  data_url?: string
}

export interface ImageStudioGenerateResponse {
  session: ImageStudioSession
  turn: ImageStudioTurn
}

export interface TelegramMediaBotConfig {
  enabled: boolean
  has_bot_token: boolean
  bot_token_masked: string
  proxy_url: string
  public_base_url: string
  admin_user_ids: number[]
  allowed_user_ids: number[]
  allowed_chat_ids: number[]
  allowed_group_ids: number[]
  allowed_models: string[]
  default_group_id?: number | null
  default_model: string
  default_video_group_id?: number | null
  default_video_model: string
  allow_user_presets: boolean
  running: boolean
  bot_username: string
  bot_first_name: string
  last_error: string
}

export interface TelegramMediaBotUpdateRequest {
  enabled?: boolean
  bot_token?: string
  clear_bot_token?: boolean
  proxy_url?: string
  public_base_url?: string
  admin_user_ids?: number[]
  allowed_user_ids?: number[]
  allowed_chat_ids?: number[]
  allowed_group_ids?: number[]
  allowed_models?: string[]
  default_group_id?: number
  default_model?: string
  default_video_group_id?: number
  default_video_model?: string
  allow_user_presets?: boolean
}

export interface TelegramMediaBotTestResult {
  ok: boolean
  username?: string
  first_name?: string
  bot_id?: number
  error?: string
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
  },

  async getTelegramConfig(): Promise<TelegramMediaBotConfig> {
    const { data } = await apiClient.get<TelegramMediaBotConfig>('/admin/image-studio/telegram')
    return data
  },

  async updateTelegramConfig(payload: TelegramMediaBotUpdateRequest): Promise<TelegramMediaBotConfig> {
    const { data } = await apiClient.put<TelegramMediaBotConfig>('/admin/image-studio/telegram', payload)
    return data
  },

  async testTelegramConnection(payload: { bot_token?: string; proxy_url?: string } = {}): Promise<TelegramMediaBotTestResult> {
    const { data } = await apiClient.post<TelegramMediaBotTestResult>('/admin/image-studio/telegram/test', payload)
    return data
  }
}
