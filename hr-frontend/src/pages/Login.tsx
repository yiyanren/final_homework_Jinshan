import { useState } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import { loginHR, registerHR } from '../api'
import { useAuth } from '../hooks/useAuth'

export default function Login() {
  const { saveUser } = useAuth()
  const navigate = useNavigate()
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [form, setForm] = useState({ username: '', password: '', confirm: '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    if (mode === 'register' && form.password !== form.confirm) {
      setError('两次密码不一致')
      return
    }
    setLoading(true)
    try {
      const fn = mode === 'login' ? loginHR : registerHR
      const res = await fn({ username: form.username, password: form.password })
      saveUser(res.data)
      navigate('/')
    } catch (err: any) {
      setError(err.response?.data?.error || (mode === 'login' ? '登录失败' : '注册失败'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-indigo-50 to-white">
      <div className="w-full max-w-md">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-16 h-16 bg-indigo-600 rounded-2xl mb-4">
            <span className="text-white text-2xl font-bold">HR</span>
          </div>
          <h1 className="text-2xl font-bold text-gray-900">HR 管理端</h1>
          <p className="text-gray-500 text-sm mt-1">金山招聘平台 · 企业管理后台</p>
        </div>

        <div className="card">
          <div className="flex rounded-lg border border-gray-200 p-1 mb-5">
            <button
              onClick={() => setMode('login')}
              className={`flex-1 py-1.5 text-sm font-medium rounded-md transition-colors ${
                mode === 'login' ? 'bg-indigo-600 text-white' : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              登录
            </button>
            <button
              onClick={() => setMode('register')}
              className={`flex-1 py-1.5 text-sm font-medium rounded-md transition-colors ${
                mode === 'register' ? 'bg-indigo-600 text-white' : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              注册
            </button>
          </div>

          {error && (
            <div className="mb-4 p-3 bg-red-50 text-red-600 rounded-lg text-sm">{error}</div>
          )}

          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="label">HR 账号</label>
              <input
                className="input-field"
                placeholder="请输入用户名"
                value={form.username}
                onChange={(e) => setForm({ ...form, username: e.target.value })}
                required
              />
            </div>
            <div>
              <label className="label">密码</label>
              <input
                type="password"
                className="input-field"
                placeholder={mode === 'register' ? '至少 6 位' : '请输入密码'}
                value={form.password}
                onChange={(e) => setForm({ ...form, password: e.target.value })}
                required
                minLength={mode === 'register' ? 6 : undefined}
              />
            </div>
            {mode === 'register' && (
              <div>
                <label className="label">确认密码</label>
                <input
                  type="password"
                  className="input-field"
                  placeholder="再次输入密码"
                  value={form.confirm}
                  onChange={(e) => setForm({ ...form, confirm: e.target.value })}
                  required
                />
              </div>
            )}
            <button type="submit" disabled={loading} className="btn-primary w-full py-2.5">
              {loading ? (mode === 'login' ? '登录中...' : '注册中...') : mode === 'login' ? '登录' : '注册'}
            </button>
          </form>
        </div>

        <p className="text-center text-xs text-gray-400 mt-4">
          候选人入口请访问{' '}
          <a href="http://localhost:5173" className="text-indigo-500 hover:underline">
            用户端
          </a>
        </p>
      </div>
    </div>
  )
}
