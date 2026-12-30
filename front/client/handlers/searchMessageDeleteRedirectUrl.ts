import type { Context } from '../types/context'
import trace from '../utils/trace'

async function searchMessageDeleteRedirectUrl(ctx: Context, next) {
	ctx.state.deleteRedirectUrl = "/search" + ctx.search

	await next()
}

export default trace(searchMessageDeleteRedirectUrl)
