import apiClient from './client'

export interface PointsResponse {
  address: string
  points: string
}

export interface AllPointsResponse {
  points: Record<string, string>
}

// 获取单个地址积分
export const getPoints = async (address: string): Promise<PointsResponse> => {
  return apiClient.get(`/points/${address}`)
}

// 获取所有积分
export const getAllPoints = async (): Promise<AllPointsResponse> => {
  return apiClient.get('/points/all')
}

// 计算用户积分
export const calculatePoints = async (address: string): Promise<PointsResponse> => {
  return apiClient.post(`/points/calculate/${address}`)
}

