import type { Context } from '../types/context'

import newMessage from './newMessage'
import publicMessage from './publicMessage';

async function treeOrMessage(ctx: Context) {
	ctx.log.info("--> treeOrMessage")

	if (ctx.userAgent.isMobile && ctx.state.isOwner) {
		await newMessage(ctx)
	} else {
		await publicMessage(ctx)
	}

	ctx.log.info("<-- treeOrMessage")
}

export default treeOrMessage
