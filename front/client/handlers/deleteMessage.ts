import type { Context } from '../types/context'

import * as is from '../third_party/is'
import deleteMessageRequest from '../api/deleteMessage'

async function deleteMessage(ctx: Context) {
	ctx.log.info("--> deleteMessage")

	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const redirectUrl = form.deleteRedirectUrl

	const response = await deleteMessageRequest(ctx.state.token, parseInt(form.id) || 0)

	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.state.error = response.error.human
		ctx.body = "error"
		return
	}

	if (is.notEmpty(redirectUrl)) {
		ctx.redirect(redirectUrl)
	} else {
		ctx.redirect(ctx.router.url('home', {idOrName: form.id}, {query: ctx.query}))
	}

	ctx.log.info("<-- deleteMessage")
}

export default deleteMessage;
