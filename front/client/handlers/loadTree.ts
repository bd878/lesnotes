import type { Context } from '../types/context'

import { EmptyMessagesList } from '../api/models/message'
import apiError from '../utils/apiError'
import readTree from '../api/readTree'
import trace from '../utils/trace'

async function loadTree(ctx: Context, next) {
	// Skip loading the tree when the message has no visible children.
	if (ctx.params.messageOrParentName && ctx.state.message?.count === 0) {
		ctx.state.tree = { ...EmptyMessagesList, parentID: ctx.state.message.ID, name: ctx.state.message.name }
		return next()
	}

	const result = await readTree(ctx.state.token, ctx.state.messageID, ctx.state.messageName,
		ctx.state.parentName, ctx.state.leaves)

	if (result.error.error) {
		return apiError(ctx, result.error)
	}

	ctx.state.tree = result.list

	await next()
}

export default trace(loadTree)
