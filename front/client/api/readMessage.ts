import api from './api'
import message from './models/message'

export default async function readMessage(token: string, user: number, id: number, name?: string) {
	const result = await api("/messages/v2/read", {
		body: { token, req: { user, id, name } },
	})

	if (result.error.error) {
		return result
	}

	return {
		message: message(result.response.messages[0]),
		error: result.error,
	}
}
