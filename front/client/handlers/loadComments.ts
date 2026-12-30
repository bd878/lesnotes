import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import listComments from '../api/listComments'
import trace from '../utils/trace'

const commentsLimit = 1_000

async function loadComments(ctx: Context, next) {
	const id = ctx.state.messageID || 0
	const name = ctx.state.messageName || ""
	const token = ctx.state.token

	const result = await listComments(token, id, name, commentsLimit, 0)

	if (result.error.error) {
		return apiError(ctx, result.error)
	}

	ctx.state.comments = result.comments

	ctx.state.comments.reverse()

	await next()
}

export default trace(loadComments)
