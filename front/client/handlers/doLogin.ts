import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import login from '../routes/login'
import Config from 'config';
import loginRequest from '../api/login'
import trace from '../utils/trace'

async function doLogin(ctx: Context, next) {
	const response = await loginRequest(ctx.request.body.login, ctx.request.body.password, ctx.state.lang)

	if (response.error.error) {
		const status = response.error.status
		if (status < 400 || status >= 500) {
			return apiError(ctx, response.error)
		}

		ctx.state.error = response.error.human || ctx.state.translate("loginFailed")
		await login(ctx)
		ctx.status = status
	} else {
		const expiresAt = new Date(response.expiresAt)
		ctx.set({
			"Set-Cookie": `token=${response.token}; Expires=${expiresAt.toUTCString()}; HttpOnly; Path=/; Secure; Domain=${Config.get("domain")}`,
		})

		await next()
	}
}

export default trace(doLogin);
