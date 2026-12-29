import type { Context } from '../types/context'

import LayoutBuilder from '../builders/layoutBuilder';
import SettingsBuilder from '../builders/settingsBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import ContentBuilder from '../builders/contentBuilder'
import HeaderBuilder from '../builders/headerBuilder';
import AuthBuilder from '../builders/authBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function homeTree(ctx: Context) {
	ctx.log.info("--> homeTree")

	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const content = new ContentBuilder()
	const settings = new SettingsBuilder(ctx.state.href, ctx.state.translate)
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)
	const messagesList = new MessagesListBuilder(ctx.state.href, ctx.state.translate, isMobile, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addSettings(settings.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize))
		.addFooter()
		.addContent(
			content
				.addMessagesTree(
					tree
						.addList(
							messagesList
								.addParentName(ctx.state.parentName)
								.addIsAuthed(ctx.state.isAuthed)
								.addTree(ctx.state.tree)
						)
				)
				.addControlPanel(
					panel.addAuth(auth.addLogout())
				)
				.addHeader(
					header
						.addNewNote(ctx.state.newNoteHref)
						.addSearch(searchForm)
				)
		)

	ctx.body = render("messageTree", layout.build(), isMobile)
	ctx.status = 200;

	ctx.log.info("<-- homeTree")
}

export default homeTree
