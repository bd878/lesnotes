import type { Context } from '../types/context'

import * as is from '../third_party/is';
import {EmptyMessage} from '../api/models/message';
import readPath from '../api/readPath'

async function messagePath(ctx: Context, next) {
	const token = ctx.state.token

	ctx.log.info("--> messagePath")

	if (is.notEmpty(ctx.state.parentName)) {
		const result = await readPath(token, 0, ctx.state.parentName)

		if (result.error.error) {
			ctx.log.error(result.error)
			ctx.body = "error"
			ctx.status = 400;
			return
		}

		if (ctx.state.isAuthed) {
			result.path.push(EmptyMessage /* root */)
		}

		result.path.reverse()

		ctx.state.messagePath = result.path
	} else if (is.notEmpty(ctx.state.message)) {
		ctx.state.messagePath = [ctx.state.isAuthed && EmptyMessage, ctx.state.message].filter(Boolean)
	}

	await next()

	ctx.log.info("<-- messagePath")
}

export default messagePath
