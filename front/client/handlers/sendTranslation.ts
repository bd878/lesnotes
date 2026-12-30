import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import * as is from '../third_party/is'
import sendTranslationRequest from '../api/sendTranslation'
import trace from '../utils/trace'

async function sendTranslation(ctx: Context) {
	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const messageID = parseInt(form.message) || 0
	const redirectUrl = form.redirectUrl

	const response = await sendTranslationRequest(ctx.state.token, messageID, form.lang, form.text, form.title)
	if (response.error.error) {
		return apiError(ctx, response.error)
	}

	if (is.notEmpty(redirectUrl)) {
		ctx.redirect(redirectUrl)
	} else {
		ctx.redirect(ctx.router.url('home', {}, {query: ctx.query}))
	}
}

export default trace(sendTranslation);
