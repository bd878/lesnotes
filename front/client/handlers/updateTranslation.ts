import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import updateTranslationRequest from '../api/updateTranslation'
import * as is from '../third_party/is'
import trace from '../utils/trace'

async function updateTranslation(ctx: Context) {
	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const messageID = parseInt(form.message) || 0
	const redirectUrl = form.redirectUrl

	const response = await updateTranslationRequest(ctx.state.token, messageID, form.lang, form.title, form.text)

	if (response.error.error) {
		return apiError(ctx, response.error)
	}

	if (is.notEmpty(redirectUrl)) {
		ctx.redirect(redirectUrl)
	} else {
		ctx.redirect(ctx.router.url('home', {}, {query: ctx.query}))
	}
}

export default trace(updateTranslation)
