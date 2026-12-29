import type { Context } from '../types/context'

import * as is from '../third_party/is';
import auth from '../api/auth'

async function authed(ctx: Context, next) {
	ctx.log.info("--> authed")

	if (is.empty(ctx.state.token)) {
		ctx.redirect('/login' + ctx.search)
		ctx.status = 302
	} else {
		const resp = await auth(ctx.state.token)
		if (resp.error.error || resp.expired) {
			ctx.log.error(resp.error)
			ctx.redirect('/login' + ctx.search)
			ctx.status = 302
		} else {
			await next()
		}
	}

	ctx.log.info("<-- authed")
}

export default authed
