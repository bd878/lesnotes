import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import * as is from '../third_party/is';
import {EmptyMessage} from '../api/models/message';
import readPath from '../api/readPath'
import trace from '../utils/trace'

async function messagePath(ctx: Context, next) {
	const token = ctx.state.token

	if (is.notEmpty(ctx.state.parentName)) {
		const result = await readPath(token, 0, ctx.state.parentName)

		if (result.error.error) {
			return apiError(ctx, result.error)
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
}

export default trace(messagePath)
