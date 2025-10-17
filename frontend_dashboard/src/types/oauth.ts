export interface OAuthClient {
  id: string
  secret: string
  domain: string
  redirectURI: string
  status: number
}

export interface AccessToken {
  id: string
  clientID: string
  userID: string
  token: string
  expiresAt: string
  createdAt: string
}

export interface AuthCode {
  id: string
  clientID: string
  userID: string
  code: string
  expiresAt: string
  createdAt: string
}