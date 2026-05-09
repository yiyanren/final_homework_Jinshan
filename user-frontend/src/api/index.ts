import http from './http'

// ── Auth ──────────────────────────────────────────────────────────────────────
export const register = (data: { username: string; password: string; role: string }) =>
  http.post('/auth/register', data)

export const login = (data: { username: string; password: string; role: string }) =>
  http.post('/auth/login', data)

// ── Jobs ──────────────────────────────────────────────────────────────────────
export const listJobs = (params?: { page?: number; page_size?: number; status?: string }) =>
  http.get('/jobs', { params })

export const getJob = (id: number) => http.get(`/jobs/${id}`)

// ── Candidate ─────────────────────────────────────────────────────────────────
export const getProfile = () => http.get('/candidate/profile')

export const updateProfile = (data: {
  name: string
  phone: string
  education: string
  university: string
  work_experience: string
  skills: string
}) => http.put('/candidate/profile', data)

export const uploadResume = (file: File) => {
  const form = new FormData()
  form.append('file', file)
  return http.post('/candidate/resume', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export const getResumeDownloadURL = () => http.get('/candidate/resume/url')

export const applyJob = (jobId: number) =>
  http.post('/candidate/apply', { job_id: jobId })
