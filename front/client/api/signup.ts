import api from './api'

export default async function signup(login: string, password: string, lang?: string) {
	const body = new FormData()

	if (login) {
		body.append("login", login)
	}
	if (password) {
		body.append("password", password)
	}

	const result = await api("/users/v1/signup", {
		body,
		headers: lang ? { "X-Language": lang } : {},
	})

	if (result.error.error) {
		return result
	}

	return {
		token: result.response.token,
		expiresAt: result.response.expires_at,
		error: result.error,
	}
}
