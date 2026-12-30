import type { Context } from '../types/context'

export default function trace(handler) {
	return async function(ctx: Context, next?) {
		ctx.log.debug("--> " + handler.name)

		try {
			return await handler(ctx, next)
		} finally {
			ctx.log.debug("<-- " + handler.name)
		}
	}
}
