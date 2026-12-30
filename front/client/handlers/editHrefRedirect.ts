import type { Context } from '../types/context'

import * as is from '../third_party/is'
import trace from '../utils/trace'

async function editHrefRedirect(ctx: Context, next) {
	if (is.notEmpty(ctx.params.parentName)) {
		// TODO: it will fail, it messageName link is edited
		ctx.state.editHrefRedirect = "/" + ctx.params.parentName + "/" + ctx.params.messageName + ctx.search
	} else if (is.notEmpty(ctx.params.messageOrParentName)) {
		ctx.state.editHrefRedirect = "/" + ctx.params.messageOrParentName + ctx.search
	} else {
		ctx.state.editHrefRedirect = ""
	}

	await next()
}

export default trace(editHrefRedirect)
