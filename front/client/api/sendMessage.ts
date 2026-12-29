import api from './api'
import message from './models/message'

export default async function sendMessage(token: string, text: string, title: string, fileIDs: number[], parentID: number, isPrivate: boolean) {
	const result = await api("/messages/v2/send", {
		body: {
			token,
			req: {
				text,
				title,
				parent: parentID,
				file_ids: fileIDs,
				private: isPrivate,
			},
		},
	})

	if (result.error.error) {
		return result
	}

	return {
		message: message(result.response.message),
		error: result.error,
	}
}
