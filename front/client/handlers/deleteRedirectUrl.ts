import type { Context } from '../types/context'

import * as is from '../third_party/is'
import trace from '../utils/trace'

async function deleteRedirectUrl(ctx: Context, next) {
	if (is.notEmpty(ctx.params.parentName)) {
		if (ctx.userAgent.isMobile) {
			ctx.state.deleteRedirectUrl = "/" + ctx.params.parentName + ctx.search
		} else {
			ctx.state.deleteRedirectUrl = "/" + ctx.params.parentName + "/new" + ctx.search
		}
	} else if (is.notEmpty(ctx.params.messageOrParentName)) {
		if (ctx.userAgent.isMobile) {
			ctx.state.deleteRedirectUrl = "/" + ctx.state.message.parentMessage.name + ctx.search
		} else {
			ctx.state.deleteRedirectUrl = "/" + ctx.state.message.parentMessage.name + "/new" + ctx.search
		}
	} else {
		ctx.state.deleteRedirectUrl = ""
	}

	await next()
}

export default trace(deleteRedirectUrl)
