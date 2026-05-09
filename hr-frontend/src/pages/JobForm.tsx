import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { createJob, updateJob, getJob } from '../api'

interface JobFormData {
  title: string
  description: string
  requirements: string
  salary_range: string
  location: string
}

export default function JobForm() {
  const { id } = useParams<{ id: string }>()
  const isEdit = !!id
  const navigate = useNavigate()
  const [form, setForm] = useState<JobFormData>({
    title: '',
    description: '',
    requirements: '',
    salary_range: '',
    location: '',
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (isEdit && id) {
      getJob(parseInt(id)).then((res) => {
        const j = res.data
        setForm({
          title: j.title,
          description: j.description,
          requirements: j.requirements,
          salary_range: j.salary_range,
          location: j.location,
        })
      })
    }
  }, [id, isEdit])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      if (isEdit) {
        await updateJob(parseInt(id!), form)
      } else {
        await createJob(form)
      }
      navigate('/jobs')
    } catch (err: any) {
      setError(err.response?.data?.error || '操作失败')
    } finally {
      setLoading(false)
    }
  }

  const field = (
    key: keyof JobFormData,
    label: string,
    placeholder: string,
    required = false,
    textarea = false
  ) => (
    <div>
      <label className="label">
        {label} {required && <span className="text-red-500">*</span>}
      </label>
      {textarea ? (
        <textarea
          className="input-field resize-none"
          rows={5}
          placeholder={placeholder}
          value={form[key]}
          onChange={(e) => setForm({ ...form, [key]: e.target.value })}
          required={required}
        />
      ) : (
        <input
          className="input-field"
          placeholder={placeholder}
          value={form[key]}
          onChange={(e) => setForm({ ...form, [key]: e.target.value })}
          required={required}
        />
      )}
    </div>
  )

  return (
    <div className="max-w-2xl">
      <div className="flex items-center gap-2 mb-6">
        <button onClick={() => navigate('/jobs')} className="text-indigo-600 text-sm hover:underline">
          ← 岗位列表
        </button>
        <span className="text-gray-300">/</span>
        <h1 className="text-2xl font-bold text-gray-900">{isEdit ? '编辑岗位' : '发布新岗位'}</h1>
      </div>

      {error && <div className="mb-4 p-3 bg-red-50 text-red-600 rounded-lg text-sm">{error}</div>}

      <div className="card">
        <form onSubmit={handleSubmit} className="space-y-5">
          {field('title', '岗位名称', '例如：高级 Go 后端工程师', true)}

          <div className="grid grid-cols-2 gap-4">
            {field('salary_range', '薪资范围', '例如：15k-25k')}
            {field('location', '工作地点', '例如：北京·朝阳区')}
          </div>

          {field('description', '岗位描述', '请详细描述岗位职责、工作内容...', true, true)}
          {field('requirements', '任职要求', '请描述候选人需要具备的技能和经验...', false, true)}

          <div className="flex gap-3 pt-2">
            <button type="submit" disabled={loading} className="btn-primary flex-1 py-2.5">
              {loading ? '保存中...' : isEdit ? '保存修改' : '发布岗位'}
            </button>
            <button
              type="button"
              onClick={() => navigate('/jobs')}
              className="btn-secondary flex-1 py-2.5"
            >
              取消
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
