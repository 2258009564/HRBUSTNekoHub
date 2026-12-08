import { computed, ref, type Ref } from 'vue'
import type { ListParams } from '../api/admin'
import { useLatestRequest } from '../m3'
import type { Paged } from '../types'

/**
 * 服务端分页列表的通用状态：页码 / 排序 / 搜索 / 状态筛选 + 竞态保护。
 */
export function usePagedList<T>(
  fetcher: (params: ListParams) => Promise<Paged<T>>,
  options: {
    pageSize?: number
    initialSort?: string
    initialOrder?: 'asc' | 'desc'
    initialStatus?: string
    extraParams?: () => Partial<ListParams>
    onError?: (error: unknown) => void
  } = {},
) {
  const pageSize = options.pageSize ?? 20
  const items = ref<T[]>([]) as Ref<T[]>
  const total = ref(0)
  const page = ref(1)
  const sortBy = ref<string | undefined>(options.initialSort)
  const order = ref<'asc' | 'desc'>(options.initialOrder ?? 'desc')
  const q = ref('')
  const status = ref(options.initialStatus ?? '')
  const loading = ref(false)

  const latest = useLatestRequest()
  const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

  async function load() {
    loading.value = true
    try {
      const extra = options.extraParams?.() ?? {}
      const res = await latest.run((signal) =>
        fetcher({
          page: page.value,
          pageSize,
          sort: sortBy.value,
          order: order.value,
          q: q.value,
          status: status.value,
          ...extra,
          signal,
        }),
      )
      if (res === undefined) return
      items.value = res.items
      total.value = res.total
      loading.value = false
    } catch (error) {
      loading.value = false
      if (options.onError) options.onError(error)
      else throw error
    }
  }

  function setSort(key: string, nextOrder: 'asc' | 'desc') {
    sortBy.value = key
    order.value = nextOrder
    page.value = 1
    return load()
  }

  function setPage(next: number) {
    page.value = next
    return load()
  }

  function setStatus(next: string) {
    status.value = next
    page.value = 1
    return load()
  }

  function setQuery(next: string) {
    q.value = next
    page.value = 1
    return load()
  }

  return {
    items,
    total,
    page,
    pageSize,
    pageCount,
    sortBy,
    order,
    q,
    status,
    loading,
    load,
    refresh: load,
    setSort,
    setPage,
    setStatus,
    setQuery,
  }
}
