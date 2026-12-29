import type { Context } from '../types/context'

import readTranslation from '../api/readTranslation'
import * as is from '../third_party/is';

async function loadTranslation(ctx: Context, next) {
	ctx.log.info("--> loadTranslation")

	if (is.notEmpty(ctx.state.trans) && is.notEmpty(ctx.state.trans.lang)) {
		const result = await readTranslation(ctx.state.token, ctx.state.messageID, ctx.state.trans.lang, ctx.state.messageName)

		if (result.error.error) {
			ctx.log.error(result.error)
			ctx.body = "error"
			ctx.status = 400
			return
		}

		ctx.state.translation = result.translation
	}

	await next()

	ctx.log.info("<-- loadTranslation")
}

export default loadTranslation
