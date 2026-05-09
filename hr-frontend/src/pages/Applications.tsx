import { useEffect, useState } from 'react'
import { listApplications, listJobs } from '../api'

interface Application {
  id: number
  job_id: number
  job_title: string
  candidate_id: number
  candidate_name: string
  phone: string
  education: string
  university: string
  work_experience: string
  skills: string
  resume_download_url: string
  applied_at: string
}

interface Job {
  id: number
  title: string
}

export default function Applications() {
  const [apps, setApps] = useState<Application[]>([])
  const [total, setTotal] = useState(0)
  const [jobs, setJobs] = useState<Job[]>([])
  const [selectedJob, setSelectedJob] = useState<number>(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [expanded, setExpanded] = useState<number | null>(null)
  const pageSize = 10

  useEffect(() => {
    listJobs({ page: 1, page_size: 100 }).then((res) => setJobs(res.data.jobs || []))
  }, [])

  useEffect(() => {
    setLoading(true)
    listApplications({ job_id: selectedJob || undefined, page, page_size: pageSize })
      .then((res) => {
        setApps(res.data.applications || [])
        setTotal(res.data.total || 0)
      })
      .finally(() => setLoading(false))
  }, [selectedJob, page])

  const totalPages = Math.ceil(total / pageSize)

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-gray-900">投递台账</h1>
        <p className="text-gray-500 text-sm mt-1">共 {total} 条投递记录</p>
      </div>

      {/* Filter */}
      <div className="flex items-center gap-3 mb-4">
        <label className="text-sm text-gray-600">按岗位筛选：</label>
        <select
          className="input-field w-56"
          value={selectedJob}
          onChange={(e) => { setSelectedJob(Number(e.target.value)); setPage(1) }}
        >
          <option value={0}>全部岗位</option>
          {jobs.map((j) => (
            <option key={j.id} value={j.id}>{j.title}</option>
          ))}
        </select>
      </div>

      {loading ? (
        <div className="flex justify-center py-12">
          <div className="w-8 h-8 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin" />
        </div>
      ) : apps.length === 0 ? (
        <div className="text-center py-16 text-gray-400">暂无投递记录</div>
      ) : (
        <div className="space-y-3">
          {apps.map((app) => (
            <div key={app.id} className="card p-0 overflow-hidden">
              <div
                className="flex items-center justify-between px-5 py-4 cursor-pointer hover:bg-gray-50 transition-colors"
                onClick={() => setExpanded(expanded === app.id ? null : app.id)}
              >
                <div className="flex items-center gap-4">
                  <div className="w-10 h-10 bg-indigo-100 rounded-full flex items-center justify-center text-indigo-600 font-semibold">
                    {app.candidate_name?.[0] || '?'}
                  </div>
                  <div>
                    <p className="font-medium text-gray-900">{app.candidate_name || '未填写'}</p>
                    <p className="text-sm text-gray-400">{app.phone} · {app.education}</p>
                  </div>
                </div>
                <div className="flex items-center gap-4 text-sm text-gray-500">
                  <span className="px-2 py-1 bg-gray-100 rounded text-xs">{app.job_title}</span>
                  <span>{new Date(app.applied_at).toLocaleDateString('zh-CN')}</span>
                  <span className="text-gray-400">{expanded === app.id ? '▲' : '▼'}</span>
                </div>
              </div>

              {expanded === app.id && (
                <div className="border-t border-gray-100 px-5 py-4 bg-gray-50">
                  <div className="grid grid-cols-2 gap-4 mb-4">
                    <div>
                      <p className="text-xs text-gray-400 mb-1">毕业院校</p>
                      <p className="text-sm text-gray-700">{app.university || '—'}</p>
                    </div>
                    <div>
                      <p className="text-xs text-gray-400 mb-1">核心技能</p>
                      <p className="text-sm text-gray-700">{app.skills || '—'}</p>
                    </div>
                  </div>
                  {app.work_experience && (
                    <div className="mb-4">
                      <p className="text-xs text-gray-400 mb-1">工作经历</p>
                      <p className="text-sm text-gray-700 whitespace-pre-wrap">{app.work_experience}</p>
                    </div>
                  )}
                  {app.resume_download_url ? (
                    <a
                      href={app.resume_download_url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="btn-primary text-sm"
                    >
                      📥 下载简历
                    </a>
                  ) : (
                    <span className="text-sm text-gray-400">暂无简历</span>
                  )}
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      {totalPages > 1 && (
        <div className="flex justify-center gap-2 mt-6">
          <button onClick={() => setPage((p) => Math.max(1, p - 1))} disabled={page === 1} className="btn-secondary px-3 py-1 text-sm">
            上一页
          </button>
          <span className="flex items-center text-sm text-gray-500">{page} / {totalPages}</span>
          <button onClick={() => setPage((p) => Math.min(totalPages, p + 1))} disabled={page === totalPages} className="btn-secondary px-3 py-1 text-sm">
            下一页
          </button>
        </div>
      )}
    </div>
  )
}
