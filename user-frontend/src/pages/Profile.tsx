import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { getProfile, updateProfile } from '../api'
import { useAuth } from '../hooks/useAuth'

interface ProfileData {
  name: string
  phone: string
  education: string
  university: string
  work_experience: string
  skills: string
}

const educationOptions = ['高中及以下', '大专', '本科', '硕士', '博士']

export default function Profile() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [form, setForm] = useState<ProfileData>({
    name: '',
    phone: '',
    education: '',
    university: '',
    work_experience: '',
    skills: '',
  })
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [message, setMessage] = useState('')

  useEffect(() => {
    if (!user) {
      navigate('/login')
      return
    }
    getProfile()
      .then((res) => {
        const p = res.data
        setForm({
          name: p.name || '',
          phone: p.phone || '',
          education: p.education || '',
          university: p.university || '',
          work_experience: p.work_experience || '',
          skills: p.skills || '',
        })
      })
      .finally(() => setLoading(false))
  }, [user, navigate])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setMessage('')
    try {
      await updateProfile(form)
      setMessage('✅ 档案保存成功')
    } catch (err: any) {
      setMessage('❌ ' + (err.response?.data?.error || '保存失败'))
    } finally {
      setSaving(false)
    }
  }

  if (loading)
    return (
      <div className="flex justify-center py-12">
        <div className="w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full animate-spin" />
      </div>
    )

  return (
    <div className="max-w-2xl mx-auto">
      <h1 className="text-2xl font-bold text-gray-900 mb-6">个人档案</h1>

      {message && (
        <div className="mb-4 p-3 bg-blue-50 text-blue-700 rounded-lg text-sm">{message}</div>
      )}

      <div className="card">
        <form onSubmit={handleSubmit} className="space-y-5">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="label">
                姓名 <span className="text-red-500">*</span>
              </label>
              <input
                className="input-field"
                placeholder="请输入真实姓名"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                required
              />
            </div>
            <div>
              <label className="label">
                联系电话 <span className="text-red-500">*</span>
              </label>
              <input
                className="input-field"
                placeholder="请输入手机号"
                value={form.phone}
                onChange={(e) => setForm({ ...form, phone: e.target.value })}
                required
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="label">
                最高学历 <span className="text-red-500">*</span>
              </label>
              <select
                className="input-field"
                value={form.education}
                onChange={(e) => setForm({ ...form, education: e.target.value })}
                required
              >
                <option value="">请选择学历</option>
                {educationOptions.map((opt) => (
                  <option key={opt} value={opt}>
                    {opt}
                  </option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">毕业院校</label>
              <input
                className="input-field"
                placeholder="请输入毕业院校"
                value={form.university}
                onChange={(e) => setForm({ ...form, university: e.target.value })}
              />
            </div>
          </div>

          <div>
            <label className="label">工作/项目经历</label>
            <textarea
              className="input-field min-h-[120px] resize-none"
              placeholder="请描述您的工作或项目经历..."
              value={form.work_experience}
              onChange={(e) => setForm({ ...form, work_experience: e.target.value })}
              rows={5}
            />
          </div>

          <div>
            <label className="label">核心技能标签</label>
            <input
              className="input-field"
              placeholder="例如：Go, React, MySQL, Docker（逗号分隔）"
              value={form.skills}
              onChange={(e) => setForm({ ...form, skills: e.target.value })}
            />
          </div>

          <button type="submit" disabled={saving} className="btn-primary w-full py-2.5">
            {saving ? '保存中...' : '保存档案'}
          </button>
        </form>
      </div>
    </div>
  )
}
