import type { Context } from '../types/context'

import signup from '../routes/signup'
import * as is from '../third_party/is'
import Config from 'config';
import api from '../api';

async function doSignup(ctx: Context, next) {
	ctx.log.info("--> doSignup")

	const response = await processSignup(ctx)

	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.state.error = response.error.human
		await signup(ctx)
	} else {
		const expiresAt = new Date(response.expiresAt)
		ctx.log.info("expiresAt", expiresAt.toString())
		ctx.set({"Set-Cookie":  "token=" + response.token + "; Expires=" + expiresAt.toString() + "; HttpOnly; Path=/; Secure; Domain=" + `${Config.get("domain")}`})

		await next()
	}

	ctx.log.info("<-- doSignup")
}

async function processSignup(ctx: Context) {
	let form = ctx.request.body


	if (is.empty(form)) {
		// let backend validate
		form = {}
	}

	return await api.signup(form.login, form.password, ctx.state.lang)
}

export default doSignup
