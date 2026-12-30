import type { Context } from '../types/context'

import MainBuilder from '../builders/mainBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import SidebarBuilder from '../builders/sidebarBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'
import trace from '../utils/trace'

async function main(ctx: Context) {
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const content = new MainBuilder(ctx.state.href, ctx.state.translate)
	const sidebar = new SidebarBuilder(ctx.state.href)

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addFooter()
		.addContent(
			content
				.addAuthorization()
				.addSidebar(sidebar)
		)

	ctx.body = render("main", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200;
}

export default trace(main);
