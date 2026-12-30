import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import readTree from '../api/readTree'
import trace from '../utils/trace'

async function loadTree(ctx: Context, next) {
	const result = await readTree(ctx.state.token, ctx.state.messageID, ctx.state.messageName,
		0, ctx.state.parentName, ctx.state.cwd.limit, ctx.state.cwd.offset, ctx.state.leaves)

	if (result.error.error) {
		return apiError(ctx, result.error)
	}

	ctx.state.tree = result.list

	await next()
}

export default trace(loadTree)
