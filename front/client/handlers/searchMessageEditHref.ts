import type { Context } from '../types/context'

import * as is from '../third_party/is'
import trace from '../utils/trace'

async function searchMessageEditHref(ctx: Context, next) {
	if (is.notEmpty(ctx.state.message.name)) {
		ctx.state.messageEditHref = "/" + ctx.state.message.name + "/edit" + ctx.search
	}

	await next()
}

export default trace(searchMessageEditHref);
