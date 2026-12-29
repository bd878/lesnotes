import api from './api'

export default function updateMessage(token: string, id: number, text?: string, title?: string, name?: string, fileIDs?: number[]) {
	return api("/messages/v2/update", {
		body: {
			token,
			req: {
				id,
				text,
				title,
				name,
				file_ids: fileIDs,
			},
		},
	})
}
