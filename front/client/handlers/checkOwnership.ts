import type { Context } from '../types/context'

// The selected note's owner can edit or delete it, change its visibility,
// and create child notes.
export async function checkMessageOwnership(ctx: Context, next) {
	ctx.state.isOwner = ctx.state.isAuthed && ctx.state.me.ID === ctx.state.message?.userID

	await next()
}

// The tree's owner can reorder the displayed notes. On /home, you can
// reorder your notes without selecting one. You can also view someone
// else's public note alongside your own tree.
export async function checkTreeOwnership(ctx: Context, next) {
	ctx.state.isTreeOwner = ctx.state.isAuthed && ctx.state.me.ID === ctx.state.tree?.messages[0]?.userID

	await next()
}
