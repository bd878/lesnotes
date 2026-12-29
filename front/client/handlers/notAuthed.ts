import type { Context } from '../types/context'

export default async function notAuthed(ctx: Context, next) {
	if (ctx.state.isAuthed) {
		ctx.redirect('/home' + ctx.search)
		ctx.status = 302
		return
	}

	await next()
}
