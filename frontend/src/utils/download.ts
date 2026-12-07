import { apiRequest } from '../api/client'

export interface TemporaryDownloadTicket {
  download_url: string
  file_name: string
  expires_in?: number
  expires_at?: string
}

/**
 * 向后端按次申请短期临时签名下载链接（默认 60 秒有效且禁止缓存），
 * 并由浏览器直接从对象存储发起下载，不暴露固定直链、也不经过服务端中转。
 */
export async function downloadMaterialDirect(materialId: number): Promise<TemporaryDownloadTicket> {
  const res = await apiRequest<TemporaryDownloadTicket>(
    `/api/materials/${materialId}/download`,
    { method: 'POST', cache: 'no-store' },
  )

  const win = window.open(res.download_url, '_blank', 'noopener,noreferrer')
  if (!win) {
    const link = document.createElement('a')
    link.href = res.download_url
    link.download = res.file_name || ''
    link.rel = 'noopener noreferrer'
    link.style.display = 'none'
    document.body.appendChild(link)
    link.click()
    link.remove()
  }

  return res
}
