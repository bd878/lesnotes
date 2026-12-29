import type { Context } from '../types/context'

export default async function authed(ctx: Context, next) {
	if (!ctx.state.isAuthed) {
		ctx.redirect('/login' + ctx.search)
		ctx.status = 302
		return
	}

	await next()
}
