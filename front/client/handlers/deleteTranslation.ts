import type { Context } from '../types/context'

import deleteTranslationRequest from '../api/deleteTranslation'
import * as is from '../third_party/is'

async function deleteTranslation(ctx: Context) {
	ctx.log.info("--> deleteTranslation")

	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const messageID = parseInt(form.message) || 0;
	const redirectUrl = form.redirectUrl

	const response = await deleteTranslationRequest(ctx.state.token, messageID, form.lang)

	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.state.error = response.error.human
		ctx.body = "error"
	} else {
		if (is.notEmpty(redirectUrl)) {
			ctx.redirect(redirectUrl)
		} else {
			ctx.redirect(ctx.router.url('home', {}, {query: ctx.query}))
		}
	}

	ctx.log.info("<-- deleteTranslation")
}

export default deleteTranslation;
