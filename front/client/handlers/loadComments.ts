import type { Context } from '../types/context'

import listComments from '../api/listComments'

const commentsLimit = 1_000

async function loadComments(ctx: Context, next) {
	const id = ctx.state.messageID || 0
	const name = ctx.state.messageName || ""
	const token = ctx.state.token

	ctx.log.info("--> loadComments", "id", id, "name", name)

	const result = await listComments(token, id, name, commentsLimit, 0)

	if (result.error.error) {
		ctx.log.error(result.error)
		ctx.body = "error"
		ctx.status = 400
		return
	}

	ctx.state.comments = result.comments

	ctx.state.comments.reverse()

	await next()

	ctx.log.info("<-- loadComments")
}

export default loadComments
