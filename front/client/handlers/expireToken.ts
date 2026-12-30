import type { Context } from '../types/context'

import Config from 'config'
import trace from '../utils/trace'

async function expireToken(ctx: Context, next) {
	ctx.set({
		"Set-Cookie": `token=; Max-Age=0; HttpOnly; Path=/; Secure; Domain=${Config.get("domain")}`,
	})

	await next()
}

export default trace(expireToken)
