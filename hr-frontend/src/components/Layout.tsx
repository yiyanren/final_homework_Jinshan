import { Outlet, NavLink, useNavigate } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'

const navItems = [
  { to: '/', label: '仪表盘', icon: '📊', end: true },
  { to: '/jobs', label: '岗位管理', icon: '💼' },
  { to: '/applications', label: '投递台账', icon: '📋' },
  { to: '/ai-chat', label: 'AI 智能问答', icon: '🤖' },
]

export default function Layout() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <div className="min-h-screen flex">
      {/* Sidebar */}
      <aside className="w-60 bg-white border-r border-gray-200 flex flex-col">
        <div className="h-16 flex items-center px-5 border-b border-gray-200">
          <div className="w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center text-white font-bold text-sm mr-2">
            HR
          </div>
          <span className="font-semibold text-gray-900">HR 管理端</span>
        </div>

        <nav className="flex-1 p-3 space-y-1">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={({ isActive }) =>
                `sidebar-link ${isActive ? 'active' : ''}`
              }
            >
              <span>{item.icon}</span>
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div className="p-3 border-t border-gray-200">
          <div className="px-3 py-2 text-sm text-gray-500 truncate">👤 {user?.username}</div>
          <button
            onClick={handleLogout}
            className="sidebar-link w-full text-red-500 hover:text-red-700 hover:bg-red-50"
          >
            <span>🚪</span>退出登录
          </button>
        </div>
      </aside>

      {/* Main content */}
      <div className="flex-1 flex flex-col min-h-screen overflow-auto">
        <header className="h-16 bg-white border-b border-gray-200 flex items-center px-6">
          <h1 className="text-gray-900 font-medium">金山招聘 · HR 管理系统</h1>
        </header>
        <main className="flex-1 p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
