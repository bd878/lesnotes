import type { Context } from '../types/context'

import * as is from '../third_party/is'

async function deleteRedirectUrl(ctx: Context, next) {
	ctx.log.info("--> deleteRedirectUrl")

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

	ctx.log.info("<-- deleteRedirectUrl")
}

export default deleteRedirectUrl
