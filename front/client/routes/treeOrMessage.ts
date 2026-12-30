import type { Context } from '../types/context'

import newMessage from './newMessage'
import publicMessage from './publicMessage';
import trace from '../utils/trace'

async function treeOrMessage(ctx: Context) {
	if (ctx.userAgent.isMobile && ctx.state.isOwner) {
		await newMessage(ctx)
	} else {
		await publicMessage(ctx)
	}
}

export default trace(treeOrMessage)
