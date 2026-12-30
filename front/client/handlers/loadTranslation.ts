import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import readTranslation from '../api/readTranslation'
import * as is from '../third_party/is';
import trace from '../utils/trace'

async function loadTranslation(ctx: Context, next) {
	if (is.notEmpty(ctx.state.trans) && is.notEmpty(ctx.state.trans.lang)) {
		const result = await readTranslation(ctx.state.token, ctx.state.messageID, ctx.state.trans.lang, ctx.state.messageName)

		if (result.error.error) {
			return apiError(ctx, result.error)
		}

		ctx.state.translation = result.translation
	}

	await next()
}

export default trace(loadTranslation)
