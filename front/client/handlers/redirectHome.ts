import trace from '../utils/trace'

async function redirectHome(ctx, next) {
	ctx.redirect(ctx.router.url("home", {}, {query: ctx.query}))
	ctx.status = 302
}

export default trace(redirectHome)
