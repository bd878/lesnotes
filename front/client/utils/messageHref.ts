export default function messageHref(id: number, name: string, parentName?: string) {
	// ID routes omit parentName. Standalone public routes have an empty parent name.
	if (parentName === undefined || !name || name === "." || name === "..") {
		return `/messages/${id}`
	}

	const parent = parentName ? "/" + encodeURIComponent(parentName) : ""

	return `${parent}/${encodeURIComponent(name)}`
}
