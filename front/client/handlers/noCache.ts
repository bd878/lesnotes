import trace from '../utils/trace'

async function noCache(ctx, next) {
	ctx.set({ 'Cache-Control': 'no-cache,max-age=0' })

	await next()
}

export default trace(noCache)
