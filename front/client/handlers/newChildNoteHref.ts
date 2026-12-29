import type { Context } from '../types/context'

import * as is from '../third_party/is'

async function newChildNoteHref(ctx: Context, next) {
	ctx.log.info("--> newChildNoteHref")

	if (is.notEmpty(ctx.state.parentName)) {
		ctx.state.newNoteHref = "/" + ctx.state.parentName + "/new" + ctx.search
	} else if (is.notEmpty(ctx.state.message)) {
		ctx.state.newNoteHref = "/" + ctx.state.message.name + "/new" + ctx.search
	}

	await next()

	ctx.log.info("<-- newChildNoteHref")
}

export default newChildNoteHref
