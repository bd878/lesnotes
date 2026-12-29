import type { Context } from '../types/context'

import * as is from '../third_party/is';
import auth from '../api/auth'

async function notAuthed(ctx: Context, next) {
	ctx.log.info("--> notAuthed")

	if (is.undef(ctx.state.token)) {
		await next()
	} else {
		const resp = await auth(ctx.state.token)
		if (resp.error.error || resp.expired) {
			await next()
		} else {
			ctx.redirect('/home' + ctx.search)
			ctx.status = 302
		}
	}

	ctx.log.info("<-- notAuthed")
}

export default notAuthed
