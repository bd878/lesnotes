import api from './api'

export default function privateMessage(token: string, id: number) {
	return api("/messages/v2/private", {
		method: "PUT",
		body: { token, req: { ids: [id] } },
	})
}
