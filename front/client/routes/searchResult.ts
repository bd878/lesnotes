import type { Context } from '../types/context'

import LayoutBuilder from '../builders/layoutBuilder';
import SettingsBuilder from '../builders/settingsBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import ContentBuilder from '../builders/contentBuilder';
import SearchMessagesListBuilder from '../builders/searchMessagesListBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function searchResult(ctx: Context) {
	ctx.log.info("--> searchResult")

	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const settings = new SettingsBuilder(ctx.state.href, ctx.state.translate)
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const content = new ContentBuilder()
	const messagesList = new SearchMessagesListBuilder(ctx.state.href, ctx.state.translate, isMobile)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)

	searchForm
		.addQuery(ctx.state.search.query)
		.addMessageID(ctx.state.search.id)
		.addMessageName(ctx.state.search.name)

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addTitle(ctx.state.search.query)
		.addSettings(settings.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize))
		.addFooter()
		.addContent(
			content
				.addHeader(
					ctx.state.isAuthed
						? header.addSearch(searchForm).addNewNote(ctx.state.newNoteHref)
						: header.addSearch(searchForm)
				)
				.addControlPanel(panel.addAuth(ctx.state.isAuthed ? auth.addLogout() : auth.addLogin()))
				.addMessagesList(messagesList.addList(ctx.state.list))
		)

	ctx.body = render("search", layout.build(), isMobile)
	ctx.status = 200;

	ctx.log.info("<-- searchResult")
}

export default searchResult
