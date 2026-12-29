import api from './api'

export default function updateTranslation(token: string, message: number, lang: string, title: string, text: string) {
	return api("/translations/v2/update", {
		method: "PUT",
		body: { token, req: { message, lang, title, text } },
	})
}
