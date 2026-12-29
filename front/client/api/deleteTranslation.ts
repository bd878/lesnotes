import api from './api'

export default function deleteTranslation(token: string, message: number, lang: string) {
	return api("/translations/v2/delete", {
		method: "DELETE",
		body: { token, req: { message, lang } },
	})
}
