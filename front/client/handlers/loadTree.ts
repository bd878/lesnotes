import type { Context } from '../types/context'

import { EmptyMessagesList } from '../api/models/message'
import api from '../api';
import * as is from '../third_party/is';

async function loadTree(ctx: Context, next) {
	ctx.log.info("--> loadTree")

	const result = await api.readTreeJson(ctx.state.token, ctx.state.messageID, ctx.state.messageName,
		0, ctx.state.parentName, ctx.state.cwd.limit, ctx.state.cwd.offset, ctx.state.leaves)

	if (is.notEmpty(result)) {
		if (result.error.error) {
			ctx.log.error(result.error)
			ctx.body = "error"
			ctx.status = 400;
			return;
		}

		ctx.state.tree = result.list
	} else {
		ctx.state.tree = EmptyMessagesList
	}

	await next()

	ctx.log.info("<-- loadTree")
}

export default loadTree
