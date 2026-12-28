import MainBuilder from '../builders/mainBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import SidebarBuilder from '../builders/sidebarBuilder';

async function main(ctx) {
	ctx.log.info("--> main")

	const { href, translate } = ctx.state

	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const content = new MainBuilder(href, translate, BACKEND_URL)
	const sidebar = new SidebarBuilder(href)

	layout
		.addFooter()
		.addContent(
			content
				.addAuthorization()
				.addSidebar(sidebar)
		)

	ctx.body = ctx.render("main", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200;

	ctx.log.info("<-- main")
}

export default main;
