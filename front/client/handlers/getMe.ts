import type { Context } from '../types/context'

import { CodeNoUser } from '../api/models/codes'
import apiError from '../utils/apiError'
import getMeRequest from '../api/getMe'
import { PublicUser } from '../api/models/user';
import trace from '../utils/trace'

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
	} else if (code === CodeNoUser && (status === 401 || status === 200)) {
		ctx.state.me = PublicUser
	} else {
		return apiError(ctx, resp.error)
	}

	await next()
}

export default trace(getMe)
