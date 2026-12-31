import type { TreePage } from '../types'

import api from './api'
import { messagesList } from './models/message'

export default async function readTree(token: string, highlight: number, highlightName: string,
	rootName: string, leaves: TreePage[]
) {
	const result = await api("/messages/v2/read_tree", {
		body: {
			token,
			req: {
				highlight,
				highlight_name: highlightName,
				name: rootName,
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
