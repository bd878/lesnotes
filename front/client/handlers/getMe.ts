import type { Context } from '../types/context'

import getMeRequest from '../api/getMe'
import { PublicUser } from '../api/models/user';

function log(f) {
	return async function getMeLog(ctx: Context, next) {
		ctx.log.info("--> getMe")
		await f(ctx, next)
		ctx.log.info("<-- getMe")
	}
}

async function getMe(ctx: Context, next) {
	const token = ctx.cookies.get("token")
	if (!token) {
		ctx.state.me = PublicUser
		return next()
	}

	const resp = await getMeRequest(token)

	const { error, status, code } = resp.error
	if (!error) {
		ctx.state.me = resp.user
	} else if (code === 12 && (status === 401 || status === 200)) {
		ctx.state.me = PublicUser
	} else {
		ctx.log.error(resp.error)
		ctx.body = "error"
		ctx.status = status >= 400 ? status : 500
		return
	}

	await next()
}

export default log(getMe)
