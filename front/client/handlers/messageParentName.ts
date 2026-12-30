import type { Context } from '../types/context'

import * as is from '../third_party/is';
import trace from '../utils/trace'

async function messageParentName(ctx: Context, next) {
	if (is.notEmpty(ctx.state.message) && is.notEmpty(ctx.state.message.parentMessage.name)) {
		ctx.state.parentName = ctx.state.message.parentMessage.name
	}

	await next()
}

export default trace(messageParentName)
