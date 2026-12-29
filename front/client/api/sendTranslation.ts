import api from './api'
import translation from './models/translation'

export default async function sendTranslation(token: string, message: number, lang: string, text: string, title: string) {
	const result = await api("/translations/v2/send", {
		body: { token, req: { message, lang, text, title } },
	})

	if (result.error.error) {
		return result
	}

	return {
		translation: translation(result.response.translation),
		error: result.error,
	}
}
