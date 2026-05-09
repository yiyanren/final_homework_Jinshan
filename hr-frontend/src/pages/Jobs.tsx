import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { listJobs, takeDownJob } from '../api'

interface Job {
  id: number
  title: string
  salary_range: string
  location: string
  status: string
  created_at: string
}

export default function Jobs() {
  const [jobs, setJobs] = useState<Job[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [actionMsg, setActionMsg] = useState('')
  const pageSize = 10

  const fetchJobs = () => {
    setLoading(true)
    listJobs({ page, page_size: pageSize })
      .then((res) => {
        setJobs(res.data.jobs || [])
        setTotal(res.data.total || 0)
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    fetchJobs()
  }, [page])

  const handleTakeDown = async (id: number) => {
    if (!confirm('确认下架该岗位？')) return
    try {
      await takeDownJob(id)
      setActionMsg('✅ 岗位已下架')
      fetchJobs()
    } catch (err: any) {
      setActionMsg('❌ ' + (err.response?.data?.error || '操作失败'))
    }
  }

  const totalPages = Math.ceil(total / pageSize)

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">岗位管理</h1>
          <p className="text-gray-500 text-sm mt-1">共 {total} 个岗位</p>
        </div>
        <Link to="/jobs/new" className="btn-primary gap-2">
          <span>➕</span>发布岗位
        </Link>
      </div>

      {actionMsg && (
        <div className="mb-4 p-3 bg-blue-50 text-blue-700 rounded-lg text-sm">{actionMsg}</div>
      )}

      {loading ? (
        <div className="flex justify-center py-12">
          <div className="w-8 h-8 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin" />
        </div>
      ) : jobs.length === 0 ? (
        <div className="text-center py-16 text-gray-400">
          <p>暂无岗位，点击右上角发布第一个岗位</p>
        </div>
      ) : (
        <div className="card p-0 overflow-hidden">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-gray-100 bg-gray-50">
                <th className="text-left px-4 py-3 text-gray-600 font-medium">岗位名称</th>
                <th className="text-left px-4 py-3 text-gray-600 font-medium">薪资</th>
                <th className="text-left px-4 py-3 text-gray-600 font-medium">地点</th>
                <th className="text-left px-4 py-3 text-gray-600 font-medium">状态</th>
                <th className="text-left px-4 py-3 text-gray-600 font-medium">发布时间</th>
                <th className="text-right px-4 py-3 text-gray-600 font-medium">操作</th>
              </tr>
            </thead>
            <tbody>
              {jobs.map((job) => (
                <tr key={job.id} className="border-b border-gray-50 hover:bg-gray-50 transition-colors">
                  <td className="px-4 py-3 font-medium text-gray-900">{job.title}</td>
                  <td className="px-4 py-3 text-green-600">{job.salary_range}</td>
                  <td className="px-4 py-3 text-gray-500">{job.location}</td>
                  <td className="px-4 py-3">
                    <span
                      className={`inline-flex px-2 py-0.5 rounded-full text-xs font-medium ${
                        job.status === 'active'
                          ? 'bg-green-100 text-green-700'
                          : 'bg-gray-100 text-gray-500'
                      }`}
                    >
                      {job.status === 'active' ? '在招' : '已下架'}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-gray-400">
                    {new Date(job.created_at).toLocaleDateString('zh-CN')}
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    <Link to={`/jobs/${job.id}/edit`} className="text-indigo-600 hover:underline text-sm">
                      编辑
                    </Link>
                    {job.status === 'active' && (
                      <button
                        onClick={() => handleTakeDown(job.id)}
                        className="text-red-500 hover:underline text-sm"
                      >
                        下架
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {totalPages > 1 && (
        <div className="flex justify-center gap-2 mt-6">
          <button
            onClick={() => setPage((p) => Math.max(1, p - 1))}
            disabled={page === 1}
            className="btn-secondary px-3 py-1 text-sm"
          >
            上一页
          </button>
          <span className="flex items-center text-sm text-gray-500">
            {page} / {totalPages}
          </span>
          <button
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
            disabled={page === totalPages}
            className="btn-secondary px-3 py-1 text-sm"
          >
            下一页
          </button>
        </div>
      )}
    </div>
  )
}
