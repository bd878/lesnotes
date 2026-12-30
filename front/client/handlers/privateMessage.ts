import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import * as is from '../third_party/is'
import privateMessageRequest from '../api/privateMessage'
import trace from '../utils/trace'

async function privateMessage(ctx: Context) {
	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const redirectUrl = form.redirectUrl
	const id = parseInt(form.id) || 0

	const response = await privateMessageRequest(ctx.state.token, id)
	if (response.error.error) {
		return apiError(ctx, response.error)
	}

	if (is.notEmpty(redirectUrl)) {
		ctx.redirect(redirectUrl)
	} else {
		ctx.redirect(ctx.router.url('message', {idOrName: form.id}, {query: ctx.query}))
	}
}

export default trace(privateMessage);
