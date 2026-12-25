import api from './api'

async function reorderMessageJson(token: string, id: number, next: number) {
	const [response, error] = await api("/messages/v2/reorder", {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: {
			token,
			// Place the message before the target in the target's list.
			req: { id, parent: -1, next },
		},
	})

	return { error, id: response?.id }
}

export default reorderMessageJson
