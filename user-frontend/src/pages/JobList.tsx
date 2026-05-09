import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { listJobs } from '../api'

interface Job {
  id: number
  title: string
  description: string
  salary_range: string
  location: string
  hr_name: string
  status: string
  created_at: string
}

export default function JobList() {
  const [jobs, setJobs] = useState<Job[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const pageSize = 10

  useEffect(() => {
    setLoading(true)
    listJobs({ page, page_size: pageSize, status: 'active' })
      .then((res) => {
        setJobs(res.data.jobs || [])
        setTotal(res.data.total || 0)
      })
      .finally(() => setLoading(false))
  }, [page])

  const totalPages = Math.ceil(total / pageSize)

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-gray-900">招聘岗位</h1>
        <p className="text-gray-500 mt-1">共 {total} 个在招岗位</p>
      </div>

      {loading ? (
        <div className="flex justify-center py-12">
          <div className="w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full animate-spin" />
        </div>
      ) : jobs.length === 0 ? (
        <div className="text-center py-16 text-gray-400">暂无在招岗位</div>
      ) : (
        <div className="grid gap-4">
          {jobs.map((job) => (
            <Link
              key={job.id}
              to={`/jobs/${job.id}`}
              className="card hover:shadow-md transition-shadow block"
            >
              <div className="flex items-start justify-between">
                <div className="flex-1">
                  <h2 className="text-lg font-semibold text-gray-900 hover:text-blue-600 transition-colors">
                    {job.title}
                  </h2>
                  <p className="text-gray-500 text-sm mt-1 line-clamp-2">{job.description}</p>
                </div>
                <div className="ml-4 text-right shrink-0">
                  <span className="text-green-600 font-semibold">{job.salary_range}</span>
                </div>
              </div>
              <div className="flex items-center gap-4 mt-3 text-sm text-gray-400">
                <span className="flex items-center gap-1">📍 {job.location}</span>
                <span className="flex items-center gap-1">👤 {job.hr_name}</span>
                <span className="flex items-center gap-1">
                  🕒 {new Date(job.created_at).toLocaleDateString('zh-CN')}
                </span>
              </div>
            </Link>
          ))}
        </div>
      )}

      {totalPages > 1 && (
        <div className="flex justify-center gap-2 mt-8">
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
