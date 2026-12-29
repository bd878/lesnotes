import api from './api'
import { searchMessagesList } from './models/searchMessage'

export default async function searchMessages(token: string, query: string, parentID: number, name: string, isPublic: number) {
	const result = await api("/search/v2/messages", {
		body: {
			token,
			req: {
				query,
				public: isPublic,
				parent_id: parentID,
				name,
			},
		},
	})

	if (result.error.error) {
		return result
	}

	return {
		list: searchMessagesList(result.response),
		error: result.error,
	}
}
