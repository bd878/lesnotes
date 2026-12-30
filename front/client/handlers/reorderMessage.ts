import type { Context } from '../types/context'

import apiError from '../utils/apiError'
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
		return apiError(ctx, response.error)
	}

	ctx.status = response.id === id ? 204 : 502
}

export default reorderMessage
