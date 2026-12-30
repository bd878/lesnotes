import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import * as is from '../third_party/is'
import updateMessageRequest from '../api/updateMessage'
import trace from '../utils/trace'

async function updateMessage(ctx: Context, next) {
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

	const messageID = parseInt(form.id) || 0;

	const response = await updateMessageRequest(ctx.state.token, messageID, form.text, form.title, form.name, fileIDs)

	if (response.error.error) {
		return apiError(ctx, response.error)
	}

	const redirectUrl = form.redirectUrl

	if (is.notEmpty(redirectUrl)) {
		ctx.redirect(redirectUrl)
	} else {
		ctx.redirect(ctx.router.url("message", {idOrName: form.id}, {query: ctx.query}))
	}
}

export default trace(updateMessage)
