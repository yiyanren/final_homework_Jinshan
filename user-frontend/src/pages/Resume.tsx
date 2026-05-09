import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { uploadResume, getResumeDownloadURL } from '../api'
import { useAuth } from '../hooks/useAuth'

const ALLOWED_TYPES = ['application/pdf', 'application/msword',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document']
const ALLOWED_EXTS = ['.pdf', '.doc', '.docx']

export default function Resume() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [resumeInfo, setResumeInfo] = useState<{ download_url: string; file_name: string; has_resume: boolean } | null>(null)
  const [file, setFile] = useState<File | null>(null)
  const [uploading, setUploading] = useState(false)
  const [message, setMessage] = useState('')
  const [loadingInfo, setLoadingInfo] = useState(true)

  useEffect(() => {
    if (!user) {
      navigate('/login')
      return
    }
    getResumeDownloadURL()
      .then((res) => setResumeInfo(res.data))
      .finally(() => setLoadingInfo(false))
  }, [user, navigate])

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0]
    if (!f) return
    setMessage('')

    const ext = f.name.toLowerCase().slice(f.name.lastIndexOf('.'))
    if (!ALLOWED_EXTS.includes(ext)) {
      setMessage('❌ 仅支持 PDF、DOC、DOCX 格式')
      return
    }
    if (f.size > 20 * 1024 * 1024) {
      setMessage('❌ 文件大小不能超过 20MB')
      return
    }
    setFile(f)
  }

  const handleUpload = async () => {
    if (!file) return
    setUploading(true)
    setMessage('')
    try {
      await uploadResume(file)
      setMessage('✅ 简历上传成功')
      setFile(null)
      // Refresh resume info
      const res = await getResumeDownloadURL()
      setResumeInfo(res.data)
    } catch (err: any) {
      setMessage('❌ ' + (err.response?.data?.error || '上传失败'))
    } finally {
      setUploading(false)
    }
  }

  if (loadingInfo)
    return (
      <div className="flex justify-center py-12">
        <div className="w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full animate-spin" />
      </div>
    )

  return (
    <div className="max-w-2xl mx-auto">
      <h1 className="text-2xl font-bold text-gray-900 mb-6">我的简历</h1>

      {resumeInfo?.has_resume && (
        <div className="card mb-6 flex items-center justify-between">
          <div>
            <p className="text-sm font-medium text-gray-700">当前简历</p>
            <p className="text-gray-500 text-sm mt-0.5">📄 {resumeInfo.file_name}</p>
          </div>
          <a
            href={resumeInfo.download_url}
            target="_blank"
            rel="noopener noreferrer"
            className="btn-secondary text-sm"
          >
            预览下载
          </a>
        </div>
      )}

      <div className="card">
        <h2 className="font-semibold text-gray-800 mb-4">
          {resumeInfo?.has_resume ? '更换简历' : '上传简历'}
        </h2>

        <div className="border-2 border-dashed border-gray-200 rounded-xl p-8 text-center hover:border-blue-300 transition-colors">
          <div className="text-4xl mb-3">📎</div>
          <p className="text-gray-600 mb-1">选择要上传的简历文件</p>
          <p className="text-gray-400 text-sm mb-4">支持 PDF、DOC、DOCX 格式，最大 20MB</p>
          <input
            type="file"
            accept=".pdf,.doc,.docx"
            onChange={handleFileChange}
            className="hidden"
            id="resume-input"
          />
          <label htmlFor="resume-input" className="btn-secondary cursor-pointer text-sm">
            选择文件
          </label>
        </div>

        {file && (
          <div className="mt-4 p-3 bg-blue-50 rounded-lg flex items-center justify-between">
            <span className="text-blue-700 text-sm">📄 {file.name}</span>
            <button onClick={() => setFile(null)} className="text-gray-400 hover:text-gray-600 text-sm">
              ✕
            </button>
          </div>
        )}

        {message && (
          <div className="mt-3 p-3 rounded-lg bg-gray-50 text-gray-700 text-sm">{message}</div>
        )}

        <button
          onClick={handleUpload}
          disabled={!file || uploading}
          className="btn-primary w-full mt-4 py-2.5"
        >
          {uploading ? '上传中...' : '确认上传'}
        </button>
      </div>
    </div>
  )
}
