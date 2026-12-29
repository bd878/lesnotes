import type { Context } from '../types/context'

import readTranslationJson, { EmptyReadTranslation } from '../api/readTranslationJson';
import * as is from '../third_party/is';

async function loadTranslation(ctx: Context, next) {
	ctx.log.info("--> loadTranslation")

	if (is.notEmpty(ctx.state.trans) && is.notEmpty(ctx.state.trans.lang)) {
		const result = await readTranslationJson(ctx.state.token, ctx.state.messageID, ctx.state.trans.lang, ctx.state.messageName)
		if (is.notEmpty(result)) {
			if (result.error.error) {
				ctx.log.error(result.error)
				ctx.body = "error"
				ctx.status = 400
				return
			}

			ctx.state.translation = result.translation
		} else {
			ctx.state.translation = EmptyReadTranslation.translation
		}
	}

	await next()

	ctx.log.info("<-- loadTranslation")
}

export default loadTranslation
