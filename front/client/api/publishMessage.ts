import api from './api'

export default function publishMessage(token: string, id: number) {
	return api("/messages/v2/publish", {
		method: "PUT",
		body: { token, req: { ids: [id] } },
	})
}
