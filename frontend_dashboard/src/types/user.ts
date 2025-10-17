export interface User {
  id: string
  userName: string
  persName: string
  mobilenumb: string
  orgCode: string
  depCode: string
}

export interface LoginResponse {
  code: number
  message: string
  data: {
    token: string
    oauthAccessToken: string
    user: User
  }
}