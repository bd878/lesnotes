import type { Context } from '../types/context'

import * as is from '../third_party/is';
import newRootMessage from './newRootMessage';
import homeTree from './homeTree';
import trace from '../utils/trace'

async function home(ctx: Context) {
	if (ctx.userAgent.isMobile) {
		if (is.notEmpty(ctx.state.tree) && ctx.state.tree.count > 0) {
			await homeTree(ctx)
		} else {
			await newRootMessage(ctx)
		}
	} else {
		await newRootMessage(ctx)
	}
}

export default trace(home)
