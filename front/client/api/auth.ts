import api from './api'

export default async function auth(token: string) {
	const result = await api("/users/v2/auth", {
		body: { token },
	})

	if (result.error.error) {
		return result
	}

	return {
		expired: result.response.expired,
		error: result.error,
	}
}
