import type { Context } from '../types/context'

export default async function requireMessageOwner(ctx: Context, next) {
	if (!ctx.state.isOwner) {
		ctx.status = 403
		return
	}

	await next()
}
