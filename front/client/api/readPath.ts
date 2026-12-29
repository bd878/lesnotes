import api from './api'
import message from './models/message'

export default async function readPath(token: string, id: number, name: string) {
	const result = await api("/messages/v2/read_path", {
		body: { token, req: { id, name } },
	})

	if (result.error.error) {
		return result
	}

	return {
		path: result.response.path.map(message),
		parentID: result.response.parent,
		error: result.error,
	}
}
