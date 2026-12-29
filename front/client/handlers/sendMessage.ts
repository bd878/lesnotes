import type { Context } from '../types/context'

import * as is from '../third_party/is'
import sendMessageRequest from '../api/sendMessage'

async function sendMessage(ctx: Context) {
	ctx.log.info("--> sendMessage")

	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	let fileIDs = []
	if (is.notEmpty(form.file_ids)) {
		if (is.array(form.file_ids)) {
			fileIDs = form.file_ids
		} else if (is.string(form.file_ids)) {
			fileIDs = JSON.parse(form.file_ids)
			if (!is.array(fileIDs)) {
				fileIDs = []
			}
		} else {
			fileIDs = [form.file_ids]
		}
	}

	fileIDs = fileIDs.map(id => parseInt(id) || 0).filter(is.notEmpty)
	const parentID = parseInt(form.message_id) || 0

	const response = await sendMessageRequest(ctx.state.token, form.text, form.title, fileIDs, parentID, true)

	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.state.error = response.error.human
		ctx.body = "error"
		return
	}

	if (is.notEmpty(form.redirectUrl)) {
		ctx.redirect(form.redirectUrl)
	} else {
		const params = new URLSearchParams(ctx.query)
		if (is.notEmpty(parentID)) {
			ctx.redirect(ctx.router.url('publicChildMessage', {parentName: form.name, messageName: response.message.name}, {query: params.toString()}))
		} else {
			ctx.redirect(ctx.router.url('message', {idOrName: response.message.ID}, {query: params.toString()}))
		}
	}

	ctx.log.info("<-- sendMessage")
}

export default sendMessage;
