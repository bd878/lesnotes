import api from './api'

export default async function reorderMessage(token: string, id: number, next: number) {
	// Place the message before the target in its sibling list.
	const result = await api("/messages/v2/reorder", {
		body: { token, req: { id, parent: -1, next } },
	})

	if (result.error.error) {
		return result
	}

	return {
		id: result.response.id,
		error: result.error,
	}
}
