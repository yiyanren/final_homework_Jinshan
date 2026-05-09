import http from './http'

// ── Auth ──────────────────────────────────────────────────────────────────────
export const loginHR = (data: { username: string; password: string }) =>
  http.post('/auth/login', { ...data, role: 'hr' })

export const registerHR = (data: { username: string; password: string }) =>
  http.post('/auth/register', { ...data, role: 'hr' })

// ── Jobs ──────────────────────────────────────────────────────────────────────
export const listJobs = (params?: { page?: number; page_size?: number; status?: string }) =>
  http.get('/jobs', { params })

export const getJob = (id: number) => http.get(`/jobs/${id}`)

export const createJob = (data: {
  title: string
  description: string
  requirements: string
  salary_range: string
  location: string
}) => http.post('/hr/jobs', data)

export const updateJob = (
  id: number,
  data: { title: string; description: string; requirements: string; salary_range: string; location: string }
) => http.put(`/hr/jobs/${id}`, data)

export const takeDownJob = (id: number) => http.patch(`/hr/jobs/${id}/takedown`)

// ── Applications ──────────────────────────────────────────────────────────────
export const listApplications = (params?: { job_id?: number; page?: number; page_size?: number }) =>
  http.get('/hr/applications', { params })

export const getCandidateResumeURL = (candidateId: number) =>
  http.get(`/hr/candidates/${candidateId}/resume`)

// ── AI Chat ───────────────────────────────────────────────────────────────────
export const sendChat = (message: string) => http.post('/hr/ai/chat', { message })
export const getChatHistory = () => http.get('/hr/ai/history')
