import { onMounted, ref, type Ref } from 'vue'

export interface PageQuery {
  page: number
  page_size: number
}

export interface PageResult<T> {
  list: T[]
  total?: number
}

export interface UseTableOptions {
  pageSize?: number
  immediate?: boolean
}

export function useTable<T = Record<string, unknown>>(
  fetcher: (query: PageQuery) => Promise<PageResult<T>>,
  options: UseTableOptions = {}
) {
  const rows = ref([]) as Ref<T[]>
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(options.pageSize ?? 20)
  const loading = ref(false)
  const error = ref<unknown>(null)
  const loaded = ref(false)
  let seq = 0

  async function load() {
    const current = ++seq
    loading.value = true
    error.value = null
    try {
      const result = await fetcher({ page: page.value, page_size: pageSize.value })
      if (current !== seq) return
      rows.value = result?.list ?? []
      total.value = Number(result?.total ?? rows.value.length)
      loaded.value = true
    } catch (err) {
      if (current !== seq) return
      error.value = err
      rows.value = []
      total.value = 0
    } finally {
      if (current === seq) loading.value = false
    }
  }

  function reload() {
    page.value = 1
    return load()
  }

  function setPage(next: number) {
    page.value = next
    return load()
  }

  function setPageSize(size: number) {
    pageSize.value = size
    page.value = 1
    return load()
  }

  if (options.immediate !== false) onMounted(load)

  return { rows, total, page, pageSize, loading, error, loaded, load, reload, setPage, setPageSize }
}
