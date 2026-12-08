import api from '../api';
import { PublicUser } from '../api/models/user';
import * as is from '../third_party/is';

function log(f) {
	return async function getMeLog(ctx, next) {
		ctx.log.info("--> getMe")
		await f(ctx, next)
		ctx.log.info("<-- getMe")
	}
}

async function getMe(ctx, next) {
	const resp = await api.getMeJson(ctx.cookies.get("token"))

	if (resp.error.error) {
		if (resp.error.code == 12) {
			ctx.state.me = PublicUser
		} else {
			ctx.log.error(resp.error)
			ctx.body = "error"
			ctx.status = 400;
			return
		}
	} else {
		ctx.state.me = resp.user
	}

	await next()
}

export default log(getMe)
