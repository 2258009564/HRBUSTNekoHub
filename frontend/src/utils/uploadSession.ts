/**
 * 批量上传断点续传持久化（IndexedDB）：
 * 保存当前未完成批次的目录归属、文件列表（含 File 对象）及各文件完成状态，
 * 以便误刷新页面后直接从已上传位置继续上传剩余文件。
 */

export interface PersistedUploadTask {
  key: string
  file: File
  hash: string
  status: 'pending' | 'uploading' | 'done' | 'error'
}

export interface PersistedUploadSession {
  id: 'active'
  category?: 'course' | 'major'
  college: string
  majorId: number
  grade: number
  courseId?: number
  courseName: string
  shareScope?: 'major' | 'college' | 'shared' | 'all'
  sharedMajorIds?: number[]
  collectionId?: number
  personalCollectionId?: number
  semester: string
  tags: string[]
  tasks: PersistedUploadTask[]
  updatedAt: number
}

const DB_NAME = 'nekohub_upload_resume'
const STORE_NAME = 'sessions'
const SESSION_KEY = 'active'

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    if (typeof indexedDB === 'undefined') {
      reject(new Error('IndexedDB unavailable'))
      return
    }
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(STORE_NAME)) {
        db.createObjectStore(STORE_NAME, { keyPath: 'id' })
      }
    }
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error ?? new Error('Failed to open IndexedDB'))
  })
}

export async function saveUploadSession(session: Omit<PersistedUploadSession, 'id' | 'updatedAt'>): Promise<void> {
  try {
    const db = await openDB()
    await new Promise<void>((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, 'readwrite')
      const store = tx.objectStore(STORE_NAME)
      store.put({
        ...session,
        id: SESSION_KEY,
        updatedAt: Date.now(),
      } satisfies PersistedUploadSession)
      tx.oncomplete = () => resolve()
      tx.onerror = () => reject(tx.error)
    })
    db.close()
  } catch {
    // 忽略存储异常，不阻断正常上传
  }
}

export async function loadUploadSession(): Promise<PersistedUploadSession | null> {
  try {
    const db = await openDB()
    const result = await new Promise<PersistedUploadSession | null>((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, 'readonly')
      const store = tx.objectStore(STORE_NAME)
      const req = store.get(SESSION_KEY)
      req.onsuccess = () => resolve((req.result as PersistedUploadSession | undefined) ?? null)
      req.onerror = () => reject(req.error)
    })
    db.close()
    if (!result || !Array.isArray(result.tasks) || result.tasks.length === 0) return null
    const hasPending = result.tasks.some((t) => t.status !== 'done')
    return hasPending ? result : null
  } catch {
    return null
  }
}

export async function clearUploadSession(): Promise<void> {
  try {
    const db = await openDB()
    await new Promise<void>((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, 'readwrite')
      const store = tx.objectStore(STORE_NAME)
      store.delete(SESSION_KEY)
      tx.oncomplete = () => resolve()
      tx.onerror = () => reject(tx.error)
    })
    db.close()
  } catch {
    // ignore
  }
}
