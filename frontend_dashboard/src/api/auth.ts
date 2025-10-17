import request from './request'
import type { LoginResponse } from '@/types/user'

export const authApi = {
  // 启动OAuth登录流程
  startLogin: () => {
    return request.get('/api/user/startLogin')
  },

  // OAuth回调处理
  oauthCallback: (code: string, state: string) => {
    return request.post<LoginResponse>('/api/oauth/callback', {
      code,
      state
    })
  },

  // 退出登录
  logout: () => {
    return request.post('/api/user/logout')
  }
}