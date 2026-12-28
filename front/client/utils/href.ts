export type Href = (path?: string, changes?: Record<string, string | null>) => string

export default function createHref(currentPath: string, search: string): Href {
	return (path = currentPath, changes) => {
		if (!changes) return path + search

		const params = new URLSearchParams(search)
		for (const [key, value] of Object.entries(changes)) {
			if (value === null) {
				params.delete(key)
			} else {
				params.set(key, value)
			}
		}

		return params.size ? path + "?" + params.toString() : path
	}
}
