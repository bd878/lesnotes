import type { Context } from '../types/context'

import readMessageJson, { EmptyReadMessage } from '../api/readMessageJson';
import * as is from '../third_party/is';

async function loadParentMessage(ctx: Context, next) {
	const token = ctx.state.token
	const userID = parseInt(ctx.params.user) || 0
	const id = ctx.state.messageID
	const name = ctx.state.parentName || ""

	ctx.log.info("--> loadParentMessage")

	let result: typeof EmptyReadMessage

	if (is.notEmpty(token)) {
		if (is.notEmpty(id)) {
			result = await readMessageJson(token, 0 /* me */, id)
		} else if (is.notEmpty(name)) {
			result = await readMessageJson(token, 0 /* me */, 0, name /* public name */)
		}
	} else if (is.notEmpty(userID)) {
		if (is.notEmpty(id)) {
			result = await readMessageJson("", userID, id)
		}
	} else if (is.notEmpty(name)) {
		result = await readMessageJson("", 0 /* public */, 0, name /* public name */)
	}

	if (is.notEmpty(result)) {
		if (result.error.error) {
			ctx.log.error(result.error)
			ctx.body = "error"
			ctx.status = 400;
			return;
		}

		ctx.state.parentMessage = result.message
		// TODO: see loadMessage : fileWithMime, sortImagesFirst
	} else {
		ctx.state.parentMessage = EmptyReadMessage.message
	}

	await next()

	ctx.log.info("<-- loadParentMessage")
}

export default loadParentMessage
