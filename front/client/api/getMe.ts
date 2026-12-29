import api from './api'
import user from './models/user'

export default async function getMe(token: string) {
	const result = await api("/users/v2/me", {
		body: { token },
	})

	if (result.error.error) {
		return result
	}

	return {
		user: user(result.response),
		error: result.error,
	}
}
