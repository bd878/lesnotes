import api from './api'
import comment from './models/comment'

export default async function listComments(token: string, message: number, name: string, limit: number, offset: number) {
	const result = await api("/comments/v2/list", {
		body: {
			token,
			req: {
				message: message || undefined,
				name: name || undefined,
				limit,
				offset,
			},
		},
	})

	if (result.error.error) {
		return result
	}

	return {
		comments: result.response.comments.map(comment),
		error: result.error,
	}
}
