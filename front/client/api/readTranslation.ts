import api from './api'
import translation from './models/translation'

export default async function readTranslation(token: string, message: number, lang: string, name?: string) {
	const result = await api("/translations/v2/read", {
		body: { token, req: { message, lang, name } },
	})

	if (result.error.error) {
		return result
	}

	return {
		translation: translation(result.response.translation),
		error: result.error,
	}
}
