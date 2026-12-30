import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import searchMessagesRequest from '../api/searchMessages'
import trace from '../utils/trace'

async function searchMessages(ctx: Context, next) {
	const token = ctx.state.token
	const isPublic = ctx.state.isAuthed ? -1 : 1;

	const resp = await searchMessagesRequest(token, ctx.state.search.query, ctx.state.search.id, ctx.state.search.name, isPublic)
	if (resp.error.error) {
		return apiError(ctx, resp.error)
	}

	ctx.state.list = resp.list

	await next()
}

export default trace(searchMessages)
