import type { Context } from '../types/context'

function isAuthed(fun: (ctx: Context, next: any) => Promise<any>): (ctx: Context, next) => Promise<any> {
	return async function ifAuthed(ctx: Context, next) {
		if (ctx.state.isAuthed) {
			await fun(ctx, next)
		} else {
			await next()
		}
	}
}

export default isAuthed