import type { Context } from '../types/context'

import * as is from '../third_party/is'
import publishMessageRequest from '../api/publishMessage'

async function publishMessage(ctx: Context, next) {
	ctx.log.info("--> publishMessage")

	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const redirectUrl = form.redirectUrl
	const id = parseInt(form.id) || 0

	const response = await publishMessageRequest(ctx.state.token, id)
	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.state.error = response.error.human
		ctx.body = "error"
		return
	}

	if (is.notEmpty(redirectUrl)) {
		ctx.redirect(redirectUrl)
	} else {
		ctx.redirect(ctx.router.url('message', {idOrName: form.id}, {query: ctx.query}))
	}

	ctx.log.info("<-- publishMessage")
}

export default publishMessage;
