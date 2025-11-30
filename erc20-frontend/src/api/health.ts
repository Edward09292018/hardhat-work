import apiClient from './client'

export interface HealthResponse {
  status: string
}

// 健康检查
export const checkHealth = async (): Promise<HealthResponse> => {
  return apiClient.get('/health')
}

