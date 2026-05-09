import { Outlet, Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'

export default function Layout() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  const handleLogout = () => {
    logout()
    navigate('/')
  }

  return (
    <div className="min-h-screen flex flex-col">
      <header className="bg-white border-b border-gray-200 sticky top-0 z-50">
        <div className="max-w-6xl mx-auto px-4 h-16 flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2">
            <div className="w-8 h-8 bg-blue-600 rounded-lg flex items-center justify-center text-white font-bold text-sm">
              金
            </div>
            <span className="font-semibold text-gray-900 text-lg">金山招聘</span>
          </Link>

          <nav className="flex items-center gap-4">
            <Link to="/" className="text-sm text-gray-600 hover:text-gray-900 transition-colors">
              岗位列表
            </Link>
            {user ? (
              <>
                <Link to="/profile" className="text-sm text-gray-600 hover:text-gray-900 transition-colors">
                  个人档案
                </Link>
                <Link to="/resume" className="text-sm text-gray-600 hover:text-gray-900 transition-colors">
                  我的简历
                </Link>
                <span className="text-sm text-gray-500">Hi, {user.username}</span>
                <button
                  onClick={handleLogout}
                  className="text-sm text-red-500 hover:text-red-700 transition-colors"
                >
                  退出
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="text-sm text-gray-600 hover:text-gray-900 transition-colors">
                  登录
                </Link>
                <Link to="/register" className="btn-primary text-sm px-3 py-1.5">
                  注册
                </Link>
              </>
            )}
          </nav>
        </div>
      </header>

      <main className="flex-1 max-w-6xl mx-auto w-full px-4 py-8">
        <Outlet />
      </main>

      <footer className="bg-white border-t border-gray-200 py-4 text-center text-sm text-gray-400">
        © 2024 金山招聘平台
      </footer>
    </div>
  )
}
