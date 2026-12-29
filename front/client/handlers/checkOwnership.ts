import type { Context } from '../types/context'

export default async function checkOwnership(ctx: Context, next) {
	ctx.state.isOwner = ctx.state.isAuthed && ctx.state.me.ID === ctx.state.message?.userID
	ctx.state.isTreeOwner = ctx.state.isAuthed && ctx.state.me.ID === ctx.state.tree?.messages[0]?.userID

	await next()
}
