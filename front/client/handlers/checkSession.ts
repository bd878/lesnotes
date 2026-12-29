import type { Context } from '../types/context'

import auth from '../api/auth'

export default async function checkSession(ctx: Context, next) {
	const token = ctx.cookies.get("token")
	if (!token) {
		return next()
	}

	const result = await auth(token)
	if (result.error.error) {
		ctx.log.error(result.error)
	} else {
		ctx.state.session = result
	}

	await next()
}
