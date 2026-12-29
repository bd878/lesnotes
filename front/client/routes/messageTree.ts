import type { Context } from '../types/context'

import * as is from '../third_party/is';
import mobileTree from './mobileTree';
import publicMessage from './publicMessage'
import newMessage from './newMessage';

async function messageTree(ctx: Context) {
	ctx.log.info("--> messageTree")

	if (is.notEmpty(ctx.state.tree) && ctx.state.tree.count > 0 && ctx.userAgent.isMobile) {
		await mobileTree(ctx)
	} else {
		if (ctx.state.isAuthed && ctx.userAgent.isMobile) {
			await newMessage(ctx)
		} else {
			await publicMessage(ctx)
		}
	}

	ctx.log.info("<-- messageTree")
}

export default messageTree
