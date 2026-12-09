import { defineStore } from 'pinia'
import { ref } from 'vue'
import { apiRequest } from '../api/client'
import type { BadgeKind, CollectionSummary, CommentItem, DynamicPostItem, Major, Material, MaterialCategory } from '../types'

export interface ViewingSpaceState {
  userId: number
  nickname: string
  avatarUrl?: string
  badge?: BadgeKind
  badgeLabel: string
  role?: 'user' | 'admin'
  majorName?: string
  isSelf: boolean
  isFollowing: boolean
  followBusy: boolean
  onToggleFollow?: () => void
  onShareSpace?: () => void
}

/**
 * 共享专业目录与侧栏/上传浮层状态：
 * 让顶栏「上传资料」、全局侧栏目录、首页与个人中心协同刷新。
 */
export const useCatalogStore = defineStore('catalog', () => {
  const majors = ref<Major[]>([])
  const majorsLoaded = ref(false)
  const majorsLoading = ref(false)
  const expanded = ref<Record<string, boolean>>({})
  const autoExpandedCollege = ref<string | null>(null)
  const activeCategory = ref<MaterialCategory>('course')
  const publicCollections = ref<CollectionSummary[]>([])
  const publicCollectionsLoaded = ref(false)
  const publicCollectionsLoading = ref(false)

  const drawerOpen = ref(false)
  const sidebarCollapsed = ref(false)
  const previewMaterial = ref<Material | null>(null)
  const previewRestoreState = ref<{
    sidebarCollapsed: boolean
    commentTarget: Material | null
    highlightCommentId: number | null
  } | null>(null)

  const materialsTotal = ref(0)
  const materialsLoading = ref(false)

  const uploadOpen = ref(false)
  const uploadRequestSeq = ref(0)
  const uploadSeq = ref(0)
  const collectionSeq = ref(0)

  const commentTarget = ref<Material | null>(null)
  const dynamicCommentTarget = ref<DynamicPostItem | null>(null)
  const highlightCommentId = ref<number | null>(null)
  const lastCommentDelta = ref<{ materialId: number; delta: number; seq: number }>({
    materialId: 0,
    delta: 0,
    seq: 0,
  })
  const lastDynamicCommentDelta = ref<{ dynamicId: number; delta: number; seq: number }>({
    dynamicId: 0,
    delta: 0,
    seq: 0,
  })
  const shareCommentTarget = ref<CommentItem | null>(null)
  const shareCommentSeq = ref(0)
  const viewingSpace = ref<ViewingSpaceState | null>(null)

  let pendingLoad: Promise<void> | null = null

  async function loadMajors(force = false) {
    if (majorsLoaded.value && !force) return
    if (pendingLoad) return pendingLoad

    majorsLoading.value = true
    pendingLoad = apiRequest<{ items: Major[] }>('/api/majors')
      .then((res) => {
        majors.value = res.items
        majorsLoaded.value = true
        const hasExpanded = Object.values(expanded.value).some(Boolean)
        const first = res.items[0]
        if (!hasExpanded && first) {
          expanded.value[first.college] = true
          autoExpandedCollege.value = first.college
        }
      })
      .catch(() => {
        if (!majorsLoaded.value) majors.value = []
      })
      .finally(() => {
        majorsLoading.value = false
        pendingLoad = null
      })

    return pendingLoad
  }

  let pendingPublicColsLoad: Promise<void> | null = null

  async function loadPublicCollections(force = false) {
    if (publicCollectionsLoaded.value && !force) return
    if (pendingPublicColsLoad) return pendingPublicColsLoad

    publicCollectionsLoading.value = true
    pendingPublicColsLoad = apiRequest<{ items: CollectionSummary[] }>('/api/major-collections')
      .then((res) => {
        publicCollections.value = res.items
        publicCollectionsLoaded.value = true
      })
      .catch(() => {
        if (!publicCollectionsLoaded.value) publicCollections.value = []
      })
      .finally(() => {
        publicCollectionsLoading.value = false
        pendingPublicColsLoad = null
      })

    return pendingPublicColsLoad
  }

  function addMajor(major: Major) {
    if (!majors.value.some((item) => item.id === major.id)) {
      majors.value.push(major)
    }
    expanded.value[major.college] = true
  }

  function toggleCollege(college: string) {
    expanded.value[college] = !expanded.value[college]
  }

  function expandCollege(college: string) {
    if (college) expanded.value[college] = true
  }

  /**
   * 同步用户所属学院的侧栏展开状态：替换之前自动展开的默认学院（保留用户手动点开的其他学院）。
   */
  function syncUserCollege(college?: string | null) {
    if (!college) return
    if (autoExpandedCollege.value && autoExpandedCollege.value !== college) {
      expanded.value[autoExpandedCollege.value] = false
    }
    expanded.value[college] = true
    autoExpandedCollege.value = college
  }

  function requestUpload() {
    uploadRequestSeq.value += 1
  }

  function notifyUploaded() {
    uploadSeq.value += 1
    loadPublicCollections(true)
  }

  function notifyCollectionsChanged() {
    collectionSeq.value += 1
    loadPublicCollections(true)
  }

  function openComments(material: Material, commentId: number | null = null) {
    dynamicCommentTarget.value = null
    highlightCommentId.value = commentId
    commentTarget.value = material
  }

  function openDynamicComments(dynamic: DynamicPostItem, commentId: number | null = null) {
    commentTarget.value = null
    highlightCommentId.value = commentId
    dynamicCommentTarget.value = dynamic
  }

  function closeComments() {
    commentTarget.value = null
    dynamicCommentTarget.value = null
    highlightCommentId.value = null
  }

  function openPreview(material: Material) {
    if (!previewMaterial.value) {
      previewRestoreState.value = {
        sidebarCollapsed: sidebarCollapsed.value,
        commentTarget: commentTarget.value,
        highlightCommentId: highlightCommentId.value,
      }
    }
    previewMaterial.value = material
    closeComments()
    sidebarCollapsed.value = true
    drawerOpen.value = false
  }

  function closePreview(restore = true) {
    previewMaterial.value = null
    if (restore && previewRestoreState.value) {
      const saved = previewRestoreState.value
      sidebarCollapsed.value = saved.sidebarCollapsed
      highlightCommentId.value = saved.highlightCommentId
      commentTarget.value = saved.commentTarget
    }
    previewRestoreState.value = null
  }

  function applyCommentCountDelta(materialId: number, delta: number) {
    if (commentTarget.value && commentTarget.value.id === materialId) {
      commentTarget.value.comment_count = Math.max(0, commentTarget.value.comment_count + delta)
    }
    lastCommentDelta.value = {
      materialId,
      delta,
      seq: lastCommentDelta.value.seq + 1,
    }
  }

  function applyDynamicCommentCountDelta(dynamicId: number, delta: number) {
    if (dynamicCommentTarget.value && dynamicCommentTarget.value.id === dynamicId) {
      dynamicCommentTarget.value.comment_count = Math.max(0, dynamicCommentTarget.value.comment_count + delta)
    }
    lastDynamicCommentDelta.value = {
      dynamicId,
      delta,
      seq: lastDynamicCommentDelta.value.seq + 1,
    }
  }

  function requestShareComment(comment: CommentItem) {
    shareCommentTarget.value = comment
    shareCommentSeq.value += 1
  }

  return {
    majors,
    majorsLoaded,
    majorsLoading,
    expanded,
    activeCategory,
    publicCollections,
    publicCollectionsLoading,
    drawerOpen,
    sidebarCollapsed,
    previewMaterial,
    materialsTotal,
    materialsLoading,
    uploadOpen,
    uploadRequestSeq,
    uploadSeq,
    collectionSeq,
    commentTarget,
    dynamicCommentTarget,
    highlightCommentId,
    lastCommentDelta,
    lastDynamicCommentDelta,
    shareCommentTarget,
    shareCommentSeq,
    viewingSpace,
    loadMajors,
    loadPublicCollections,
    addMajor,
    toggleCollege,
    expandCollege,
    syncUserCollege,
    requestUpload,
    notifyUploaded,
    notifyCollectionsChanged,
    openComments,
    openDynamicComments,
    closeComments,
    openPreview,
    closePreview,
    applyCommentCountDelta,
    applyDynamicCommentCountDelta,
    requestShareComment,
  }
})
