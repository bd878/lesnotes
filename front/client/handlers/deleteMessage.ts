import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import * as is from '../third_party/is'
import deleteMessageRequest from '../api/deleteMessage'
import trace from '../utils/trace'

async function deleteMessage(ctx: Context) {
	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const redirectUrl = form.deleteRedirectUrl

	const response = await deleteMessageRequest(ctx.state.token, parseInt(form.id) || 0)

	if (response.error.error) {
		return apiError(ctx, response.error)
	}

	if (is.notEmpty(redirectUrl)) {
		ctx.redirect(redirectUrl)
	} else {
		ctx.redirect(ctx.router.url('home', {idOrName: form.id}, {query: ctx.query}))
	}
}

export default trace(deleteMessage);
