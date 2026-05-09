import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { listJobs, listApplications } from '../api'
import { useAuth } from '../hooks/useAuth'

export default function Dashboard() {
  const { user } = useAuth()
  const [jobCount, setJobCount] = useState(0)
  const [activeJobCount, setActiveJobCount] = useState(0)
  const [applicationCount, setApplicationCount] = useState(0)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([
      listJobs({ page: 1, page_size: 1 }),
      listJobs({ page: 1, page_size: 1, status: 'active' }),
      listApplications({ page: 1, page_size: 1 }),
    ])
      .then(([all, active, apps]) => {
        setJobCount(all.data.total || 0)
        setActiveJobCount(active.data.total || 0)
        setApplicationCount(apps.data.total || 0)
      })
      .finally(() => setLoading(false))
  }, [])

  const stats = [
    { label: '发布岗位总数', value: jobCount, icon: '💼', color: 'bg-indigo-50 text-indigo-600' },
    { label: '在招岗位', value: activeJobCount, icon: '✅', color: 'bg-green-50 text-green-600' },
    { label: '收到投递', value: applicationCount, icon: '📋', color: 'bg-orange-50 text-orange-600' },
  ]

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-gray-900">欢迎回来，{user?.username} 👋</h1>
        <p className="text-gray-500 mt-1 text-sm">这里是您的招聘数据概览</p>
      </div>

      {loading ? (
        <div className="flex justify-center py-12">
          <div className="w-8 h-8 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin" />
        </div>
      ) : (
        <div className="grid grid-cols-3 gap-4 mb-8">
          {stats.map((s) => (
            <div key={s.label} className="card">
              <div className={`inline-flex p-3 rounded-lg ${s.color} mb-3`}>
                <span className="text-xl">{s.icon}</span>
              </div>
              <p className="text-3xl font-bold text-gray-900">{s.value}</p>
              <p className="text-sm text-gray-500 mt-1">{s.label}</p>
            </div>
          ))}
        </div>
      )}

      <div className="grid grid-cols-2 gap-4">
        <div className="card">
          <h2 className="font-semibold text-gray-800 mb-4">快捷操作</h2>
          <div className="space-y-2">
            <Link to="/jobs/new" className="btn-primary w-full justify-start gap-2">
              <span>➕</span>发布新岗位
            </Link>
            <Link to="/applications" className="btn-secondary w-full justify-start gap-2">
              <span>📋</span>查看投递台账
            </Link>
            <Link to="/ai-chat" className="btn-secondary w-full justify-start gap-2">
              <span>🤖</span>AI 智能问答
            </Link>
          </div>
        </div>

        <div className="card">
          <h2 className="font-semibold text-gray-800 mb-4">使用指南</h2>
          <ul className="space-y-2 text-sm text-gray-600">
            <li className="flex items-start gap-2">
              <span className="text-indigo-500 mt-0.5">①</span>
              在「岗位管理」发布、编辑或下架招聘岗位
            </li>
            <li className="flex items-start gap-2">
              <span className="text-indigo-500 mt-0.5">②</span>
              在「投递台账」查看候选人档案和简历
            </li>
            <li className="flex items-start gap-2">
              <span className="text-indigo-500 mt-0.5">③</span>
              在「AI 问答」用自然语言查询招聘数据
            </li>
          </ul>
        </div>
      </div>
    </div>
  )
}
