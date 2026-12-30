import type { Context } from '../types/context'

import * as is from '../third_party/is'
import trace from '../utils/trace'

async function newChildNoteHref(ctx: Context, next) {
	if (is.notEmpty(ctx.state.parentName)) {
		ctx.state.newNoteHref = "/" + ctx.state.parentName + "/new" + ctx.search
	} else if (is.notEmpty(ctx.state.message)) {
		ctx.state.newNoteHref = "/" + ctx.state.message.name + "/new" + ctx.search
	}

	await next()
}

export default trace(newChildNoteHref)
