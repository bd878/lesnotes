import type { Context } from '../types/context'

import * as is from '../third_party/is';
import newMessage from './newMessage'
import publicMessage from './publicMessage';

async function treeOrMessage(ctx: Context) {
	ctx.log.info("--> treeOrMessage")

	if (is.notEmpty(ctx.state.tree) && ctx.state.tree.count > 0 && !ctx.userAgent.isMobile) {
		await publicMessage(ctx)
	} else {
		if (ctx.state.isAuthed) {
			if (ctx.userAgent.isMobile) {
				await newMessage(ctx)
			} else {
				await publicMessage(ctx)
			}
		} else {
			await publicMessage(ctx)
		}
	}

	ctx.log.info("<-- treeOrMessage")
}

export default treeOrMessage
