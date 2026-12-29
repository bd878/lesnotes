import type { Context } from '../types/context'

import signup from '../routes/signup'
import Config from 'config';
import signupRequest from '../api/signup'

async function doSignup(ctx: Context, next) {
	ctx.log.info("--> doSignup")

	const { login: username, password } = ctx.request.body ?? {}
	const response = await signupRequest(username, password, ctx.state.lang)

	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.state.error = response.error.human
		await signup(ctx)
	} else {
		const expiresAt = new Date(response.expiresAt)
		ctx.set({
			"Set-Cookie": `token=${response.token}; Expires=${expiresAt.toUTCString()}; HttpOnly; Path=/; Secure; Domain=${Config.get("domain")}`,
		})

		await next()
	}

	ctx.log.info("<-- doSignup")
}

export default doSignup
