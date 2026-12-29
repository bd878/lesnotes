import type { Context } from '../types/context'

import reorderMessageRequest from '../api/reorderMessage'

async function reorderMessage(ctx: Context) {
	const token = ctx.state.token
	if (!token) {
		ctx.status = 401
		return
	}

	const { id, next } = ctx.request.body ?? {}
	if (!Number.isSafeInteger(id) || id <= 0 || !Number.isSafeInteger(next) || next <= 0 || id === next) {
		ctx.status = 400
		return
	}

	const response = await reorderMessageRequest(token, id, next)
	if (response.error.error) {
		ctx.log.error(response.error)
		ctx.status = response.error.status >= 400 ? response.error.status : 502
		return
	}

	ctx.status = response.id === id ? 204 : 502
}

export default reorderMessage
