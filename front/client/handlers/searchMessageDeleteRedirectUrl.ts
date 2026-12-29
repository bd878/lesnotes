import type { Context } from '../types/context'

async function searchMessageDeleteRedirectUrl(ctx: Context, next) {
	ctx.log.info("--> deleteRedirectUrl")

	ctx.state.deleteRedirectUrl = "/search" + ctx.search

	await next()

	ctx.log.info("<-- deleteRedirectUrl")
}

export default searchMessageDeleteRedirectUrl
