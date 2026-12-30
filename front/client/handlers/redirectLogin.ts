import trace from '../utils/trace'

async function redirectLogin(ctx, next) {
	ctx.redirect("/login" + ctx.search)
	ctx.status = 302
}

export default trace(redirectLogin)
