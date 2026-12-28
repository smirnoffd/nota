export type TiptapJSON = {
  type: string
  content?: TiptapJSON[]
  text?: string
  [key: string]: unknown
}

export type PageSummary = {
  id: number
  parent_id: number | null
  title: string
  is_folder: boolean
  icon_type: string
  icon_value: string
  cover_type: string
  cover_value: string
  updated_at: string
}

export type Page = PageSummary & {
  content: TiptapJSON
}

export type SearchResult = PageSummary & {
  snippet: string
}

export type User = {
  id: number
  username: string
}

export type UploadedAsset = {
  id: number
  url: string
  mime_type: string
}

export type Share = {
  token: string
  page_id: number
  permission: 'read' | 'write'
  created_at: string
}

export type SharedPayload = {
  token: string
  permission: 'read' | 'write'
  target: Page
  pages: PageSummary[]
}

export const emptyDocument: TiptapJSON = {
  type: 'doc',
  content: [{ type: 'paragraph' }],
}
