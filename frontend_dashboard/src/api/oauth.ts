import request from './request'
import type { OAuthClient, AccessToken, AuthCode } from '@/types/oauth'
import type { User } from '@/types/user'

export const oauthApi = {
  // 获取用户信息
  getUserProfile: () => {
    return request.get<User>('/oauth/profile')
  },

  // 获取OAuth客户端列表
  getClients: () => {
    return request.get<OAuthClient[]>('/oauth/clients')
  },

  // 获取访问令牌列表
  getAccessTokens: () => {
    return request.get<AccessToken[]>('/oauth/tokens')
  },

  // 获取授权码列表
  getAuthCodes: () => {
    return request.get<AuthCode[]>('/oauth/codes')
  },

  // 撤销访问令牌
  revokeToken: (tokenId: string) => {
    return request.delete(`/oauth/tokens/${tokenId}`)
  }
}