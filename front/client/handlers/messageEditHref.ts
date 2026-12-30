import type { Context } from '../types/context'

import * as is from '../third_party/is'
import trace from '../utils/trace'

async function messageEditHref(ctx: Context, next) {
	if (is.notEmpty(ctx.state.parentName)) {
		ctx.state.messageEditHref = ctx.path + "/edit" + ctx.search
	}

	await next()
}

export default trace(messageEditHref)
