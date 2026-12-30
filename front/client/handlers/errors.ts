import errorPage from '../routes/errorPage'

export default async function errors(ctx, next) {
	try {
		await next()
	} catch (error) {
		if (ctx.headerSent) {
			throw error
		}

		const status = error?.status
		ctx.body = null
		ctx.status = Number.isInteger(status) && status >= 400 && status < 600 ? status : 500
		if (ctx.status >= 500) {
			ctx.log.error(error)
		}
	}

	if (ctx.status < 400 || ctx.headerSent) {
		return
	}

	ctx.set('Cache-Control', 'no-store')
	if (ctx.body != null) {
		return
	}

	const format = ctx.is('json') ? 'json' : ctx.accepts('html', 'json')

	if (format === 'json') {
		ctx.body = { status: ctx.status }
		// Setting the body can change Koa's implicit 404 to 200.
		ctx.status = ctx.body.status
		return
	}

	if (format !== 'html') {
		return
	}

	try {
		errorPage(ctx)
	} catch (error) {
		ctx.log.error(error)
		ctx.body = 'Internal server error'
		ctx.status = 500
	}
}
