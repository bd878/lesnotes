import api from './api'

export default function deleteMessage(token: string, id: number) {
	return api("/messages/v2/delete", {
		method: "DELETE",
		body: { token, req: { ids: [id] } },
	})
}
