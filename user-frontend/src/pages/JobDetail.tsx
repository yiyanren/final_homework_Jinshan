import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { getJob, applyJob, getProfile } from '../api'
import { useAuth } from '../hooks/useAuth'

interface Job {
  id: number
  title: string
  description: string
  requirements: string
  salary_range: string
  location: string
  hr_name: string
  status: string
  created_at: string
}

export default function JobDetail() {
  const { id } = useParams<{ id: string }>()
  const { user } = useAuth()
  const navigate = useNavigate()
  const [job, setJob] = useState<Job | null>(null)
  const [loading, setLoading] = useState(true)
  const [applying, setApplying] = useState(false)
  const [message, setMessage] = useState('')
  const [applied, setApplied] = useState(false)

  useEffect(() => {
    if (!id) return
    getJob(parseInt(id))
      .then((res) => setJob(res.data))
      .finally(() => setLoading(false))
  }, [id])

  const handleApply = async () => {
    if (!user) {
      navigate('/login')
      return
    }
    setApplying(true)
    setMessage('')
    try {
      // Check profile completeness before attempting
      const profileRes = await getProfile()
      const profile = profileRes.data
      if (!profile.name || !profile.phone || !profile.education) {
        setMessage('⚠️ 请先完善个人档案（姓名、电话、学历为必填）')
        return
      }
      if (!profile.has_resume) {
        setMessage('⚠️ 请先上传简历后再投递')
        return
      }
      await applyJob(job!.id)
      setApplied(true)
      setMessage('✅ 投递成功！')
    } catch (err: any) {
      setMessage('❌ ' + (err.response?.data?.error || '投递失败'))
    } finally {
      setApplying(false)
    }
  }

  if (loading)
    return (
      <div className="flex justify-center py-12">
        <div className="w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full animate-spin" />
      </div>
    )

  if (!job) return <div className="text-center py-12 text-gray-400">岗位不存在</div>

  return (
    <div className="max-w-3xl mx-auto">
      <button onClick={() => navigate(-1)} className="text-blue-600 text-sm mb-4 hover:underline">
        ← 返回列表
      </button>

      <div className="card">
        <div className="flex items-start justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">{job.title}</h1>
            <div className="flex items-center gap-4 mt-2 text-sm text-gray-500">
              <span>📍 {job.location}</span>
              <span>👤 {job.hr_name}</span>
              <span>🕒 {new Date(job.created_at).toLocaleDateString('zh-CN')}</span>
            </div>
          </div>
          <span className="text-xl font-semibold text-green-600 shrink-0 ml-4">
            {job.salary_range}
          </span>
        </div>

        <hr className="my-5 border-gray-100" />

        <section className="mb-5">
          <h2 className="font-semibold text-gray-800 mb-2">岗位描述</h2>
          <p className="text-gray-600 whitespace-pre-wrap leading-relaxed">{job.description}</p>
        </section>

        {job.requirements && (
          <section className="mb-5">
            <h2 className="font-semibold text-gray-800 mb-2">任职要求</h2>
            <p className="text-gray-600 whitespace-pre-wrap leading-relaxed">{job.requirements}</p>
          </section>
        )}

        {message && (
          <div className="mb-4 p-3 rounded-lg bg-blue-50 text-blue-700 text-sm">{message}</div>
        )}

        {user ? (
          <button
            onClick={handleApply}
            disabled={applying || applied || job.status !== 'active'}
            className="btn-primary w-full py-3 text-base"
          >
            {applying ? '投递中...' : applied ? '已投递' : '一键投递'}
          </button>
        ) : (
          <div className="text-center py-3 text-gray-500 text-sm bg-gray-50 rounded-lg">
            <button onClick={() => navigate('/login')} className="text-blue-600 hover:underline">
              登录
            </button>{' '}
            后即可投递该岗位
          </div>
        )}
      </div>
    </div>
  )
}
