import type { Context } from '../types/context'

import login from '../routes/login'
import Config from 'config';
import loginRequest from '../api/login'

async function doLogin(ctx: Context, next) {
	ctx.log.info("--> doLogin")

	const { login: username, password } = ctx.request.body ?? {}
	const response = await loginRequest(username, password, ctx.state.lang)

	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.state.error = response.error.human
		await login(ctx)
	} else {
		const expiresAt = new Date(response.expiresAt)
		ctx.set({
			"Set-Cookie": `token=${response.token}; Expires=${expiresAt.toUTCString()}; HttpOnly; Path=/; Secure; Domain=${Config.get("domain")}`,
		})

		await next()
	}

	ctx.log.info("<-- doLogin")
}

export default doLogin;
