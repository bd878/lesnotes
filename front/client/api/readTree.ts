import api from './api'
import { messagesList } from './models/message'
import type { IDLimitOffset } from '../types'

export default async function readTree(token: string, highlight: number, highlightName: string,
	rootID: number, rootName: string, limit: number, offset: number, leaves: IDLimitOffset[]
) {
	const result = await api("/messages/v2/read_tree", {
		body: {
			token,
			req: {
				highlight,
				highlight_name: highlightName,
				root: rootID,
				name: rootName,
				limit,
				offset,
				leaves,
			},
		},
	})

	if (result.error.error) {
		return result
	}

	return {
		list: messagesList(result.response.list),
		error: result.error,
	}
}
