import { useState, useCallback } from 'react'

export interface UserInfo {
  token: string
  user_id: number
  role: string
  username: string
}

export function useAuth() {
  const [user, setUser] = useState<UserInfo | null>(() => {
    try {
      const raw = localStorage.getItem('user')
      return raw ? JSON.parse(raw) : null
    } catch {
      return null
    }
  })

  const saveUser = useCallback((info: UserInfo) => {
    localStorage.setItem('token', info.token)
    localStorage.setItem('user', JSON.stringify(info))
    setUser(info)
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    setUser(null)
  }, [])

  return { user, saveUser, logout, isLoggedIn: !!user }
}
