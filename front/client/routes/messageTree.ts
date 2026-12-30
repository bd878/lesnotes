import type { Context } from '../types/context'

import * as is from '../third_party/is';
import mobileTree from './mobileTree';
import publicMessage from './publicMessage'
import newMessage from './newMessage';
import trace from '../utils/trace'

async function messageTree(ctx: Context) {
	if (is.notEmpty(ctx.state.tree) && ctx.state.tree.count > 0 && ctx.userAgent.isMobile) {
		await mobileTree(ctx)
	} else {
		if (ctx.state.isOwner && ctx.userAgent.isMobile) {
			await newMessage(ctx)
		} else {
			await publicMessage(ctx)
		}
	}
}

export default trace(messageTree)
