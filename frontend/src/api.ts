import type { Page, PageSummary, SearchResult, SharedPayload, Share, TiptapJSON, UploadedAsset, User } from './types'

async function request<T>(url: string, options: RequestInit = {}): Promise<T> {
  const isFormData = options.body instanceof FormData
  const response = await fetch(url, {
    ...options,
    credentials: 'include',
    headers: {
      ...(options.body && !isFormData ? { 'Content-Type': 'application/json' } : {}),
      ...options.headers,
    },
  })
  if (!response.ok) {
    const body = await response.json().catch(() => null) as { error?: string } | null
    throw new Error(body?.error || `Request failed (${response.status})`)
  }
  if (response.status === 204) {
    return undefined as T
  }
  return response.json() as Promise<T>
}

function exportDownloadName(response: Response, fallback: string) {
  const disposition = response.headers.get('Content-Disposition') ?? ''
  const encoded = disposition.match(/filename\*\s*=\s*(?:UTF-8'')?([^;]+)/i)
  if (encoded) {
    try {
      return decodeURIComponent(encoded[1].trim().replace(/^UTF-8''/i, '').replace(/^["']|["']$/g, ''))
    } catch {
      return fallback
    }
  }
  const plain = disposition.match(/filename\s*=\s*"([^"]+)"/i)
  return plain?.[1] || fallback
}

export const api = {
  me: () => request<User>('/api/auth/me'),
  login: (username: string, password: string) => request<User>('/api/auth/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  }),
  logout: () => request<{ ok: boolean }>('/api/auth/logout', { method: 'POST' }),
  pages: () => request<PageSummary[]>('/api/pages'),
  page: (id: number) => request<Page>(`/api/pages/${id}`),
  createPage: (title: string, parentId: number | null = null) => request<Page>('/api/pages', {
    method: 'POST',
    body: JSON.stringify({ title, parent_id: parentId, is_folder: false }),
  }),
  createFolder: (title: string, parentId: number | null = null) => request<Page>('/api/pages', {
    method: 'POST',
    body: JSON.stringify({ title, parent_id: parentId, is_folder: true }),
  }),
  updatePage: (id: number, changes: { title?: string; content?: TiptapJSON; parent_id?: number | null; icon_type?: string; icon_value?: string; cover_type?: string; cover_value?: string }) => request<Page>(`/api/pages/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(changes),
  }),
  copyPage: (id: number) => request<Page>(`/api/pages/${id}/copy`, { method: 'POST' }),
  trashPage: (id: number) => request<{ ok: boolean }>(`/api/pages/${id}`, { method: 'DELETE' }),
  trash: () => request<PageSummary[]>('/api/trash'),
  restorePage: (id: number) => request<{ ok: boolean }>(`/api/trash/${id}/restore`, { method: 'POST' }),
  deletePageForever: (id: number) => request<{ ok: boolean }>(`/api/trash/${id}`, { method: 'DELETE' }),
  shares: (id: number) => request<Share[]>(`/api/pages/${id}/shares`),
  createShare: (id: number, permission: 'read' | 'write') => request<Share>(`/api/pages/${id}/share`, {
    method: 'POST',
    body: JSON.stringify({ permission }),
  }),
  revokeShare: (token: string) => request<{ ok: boolean }>(`/api/shares/${token}`, { method: 'DELETE' }),
  shared: (token: string) => request<SharedPayload>(`/api/public/shares/${token}`),
  sharedPage: (token: string, id: number) => request<Page>(`/api/public/shares/${token}/pages/${id}`),
  sharedUpdate: (token: string, id: number, changes: { title?: string; content?: TiptapJSON; icon_type?: string; icon_value?: string; cover_type?: string; cover_value?: string }) => request<Page>(`/api/public/shares/${token}/pages/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(changes),
  }),
  sharedCreate: (token: string, parentId: number, title: string, isFolder: boolean) => request<Page>(`/api/public/shares/${token}/pages`, {
    method: 'POST',
    body: JSON.stringify({ title, parent_id: parentId, is_folder: isFolder }),
  }),
  exportPage: async (id: number, format: 'docx' | 'pdf' | 'md', filename: string) => {
    const exportUrl = `/api/pages/${id}/export?format=${format}`
    const response = await fetch(exportUrl, { credentials: 'include' })
    if (!response.ok) {
      const body = await response.json().catch(() => null) as { error?: string } | null
      throw new Error(body?.error || `Export failed (${response.status})`)
    }
    const fallback = `${(filename.trim() || 'document').replace(/[\\/:*?"<>|]/g, '-')}.${format}`
    const isIOS = /iPad|iPhone|iPod/.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)
    if (isIOS) {
      window.location.assign(exportUrl)
      return
    }
    const blob = await response.blob()
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = exportDownloadName(response, fallback)
    document.body.appendChild(link)
    link.click()
    link.remove()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  },
  importDocument: (file: File, parentId: number | null) => {
    const body = new FormData()
    body.append('file', file)
    if (parentId !== null) body.append('parent_id', String(parentId))
    return request<Page>('/api/import', { method: 'POST', body })
  },
  uploadAsset: (file: File, kind: 'icon' | 'cover') => {
    const body = new FormData()
    body.append('kind', kind)
    body.append('file', file)
    return request<UploadedAsset>('/api/assets', { method: 'POST', body })
  },
  search: (query: string) => request<SearchResult[]>(`/api/search?q=${encodeURIComponent(query)}`),
}
