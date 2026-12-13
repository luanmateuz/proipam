const PAGE_SIZE = 100

interface PagedResponse {
  total: number
}

export function useFetchAll() {
  const api = useApi()

  async function fetchAll<TResponse extends PagedResponse, TItem>(
    path: string,
    items: (response: TResponse) => TItem[] | undefined
  ): Promise<TItem[]> {
    const separator = path.includes('?') ? '&' : '?'
    const collected: TItem[] = []

    for (let page = 1; ; page++) {
      const response = await api<TResponse>(
        `${path}${separator}page=${page}&limit=${PAGE_SIZE}`
      )

      const pageItems = items(response) ?? []
      collected.push(...pageItems)

      if (pageItems.length === 0 || collected.length >= response.total) {
        return collected
      }
    }
  }

  return { fetchAll }
}
