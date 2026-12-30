import * as is from '../third_party/is'
import trace from '../utils/trace'

async function redirectSearch(ctx, next) {
	let form = ctx.request.body

	if (is.empty(form)) {
		form = {}
	}

	const params = new URLSearchParams(ctx.query)
	params.set("q", form.query)
	params.set("id", form.message_id)
	params.set("name", form.name)

	ctx.redirect(ctx.router.url('search', {}, {query: params.toString()}))
	ctx.status = 302
}

export default trace(redirectSearch)
