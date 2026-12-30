import type { Context } from '../types/context'

import { CodeNoUser, CodeTokenExpired, CodeWrongToken } from '../api/models/codes'
import apiError from '../utils/apiError'
import expireToken from './expireToken'
import auth from '../api/auth'

export default async function checkSession(ctx: Context, next) {
	const token = ctx.cookies.get("token")
	if (!token) {
		return next()
	}

	const result = await auth(token)
	if (!result.error.error) {
		ctx.state.session = result
		return next()
	}

	const { status, code } = result.error
	const invalidToken = status === 401 && (code === CodeTokenExpired || code === CodeWrongToken)
	const missingUser = status === 404 && code === CodeNoUser

	if (invalidToken || missingUser) {
		return expireToken(ctx, next)
	}

	return apiError(ctx, result.error)
}
