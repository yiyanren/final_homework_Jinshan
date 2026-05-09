import { useState, useCallback } from 'react'

export interface HRUser {
  token: string
  user_id: number
  role: string
  username: string
}

export function useAuth() {
  const [user, setUser] = useState<HRUser | null>(() => {
    try {
      const raw = localStorage.getItem('hr_user')
      return raw ? JSON.parse(raw) : null
    } catch {
      return null
    }
  })

  const saveUser = useCallback((info: HRUser) => {
    localStorage.setItem('hr_token', info.token)
    localStorage.setItem('hr_user', JSON.stringify(info))
    setUser(info)
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem('hr_token')
    localStorage.removeItem('hr_user')
    setUser(null)
  }, [])

  return { user, saveUser, logout, isLoggedIn: !!user }
}
