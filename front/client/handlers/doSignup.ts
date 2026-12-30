import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import signup from '../routes/signup'
import Config from 'config';
import signupRequest from '../api/signup'
import trace from '../utils/trace'

async function doSignup(ctx: Context, next) {
	const { login: username, password } = ctx.request.body ?? {}
	const response = await signupRequest(username, password, ctx.state.lang)

	if (response.error.error) {
		const status = response.error.status
		if (status < 400 || status >= 500) {
			return apiError(ctx, response.error)
		}

		ctx.state.error = response.error.human || ctx.state.translate("signupFailed")
		await signup(ctx)
		ctx.status = status
	} else {
		const expiresAt = new Date(response.expiresAt)
		ctx.set({
			"Set-Cookie": `token=${response.token}; Expires=${expiresAt.toUTCString()}; HttpOnly; Path=/; Secure; Domain=${Config.get("domain")}`,
		})

		await next()
	}
}

export default trace(doSignup)
