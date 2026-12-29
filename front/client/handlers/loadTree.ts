import type { Context } from '../types/context'

import readTree from '../api/readTree'

async function loadTree(ctx: Context, next) {
	ctx.log.info("--> loadTree")

	const result = await readTree(ctx.state.token, ctx.state.messageID, ctx.state.messageName,
		0, ctx.state.parentName, ctx.state.cwd.limit, ctx.state.cwd.offset, ctx.state.leaves)

	if (result.error.error) {
		ctx.log.error(result.error)
		ctx.body = "error"
		ctx.status = 400;
		return;
	}

	ctx.state.tree = result.list

	await next()

	ctx.log.info("<-- loadTree")
}

export default loadTree
