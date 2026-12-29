import api from './api'

export default async function sendComment(token: string, message: number, text: string) {
	const result = await api("/comments/v2/send", {
		body: { token, req: { message, text } },
	})

	if (result.error.error) {
		return result
	}

	return {
		id: result.response.id,
		error: result.error,
	}
}
