import type { Context } from '../types/context'

import LayoutBuilder from '../builders/layoutBuilder';
import SettingsBuilder from '../builders/settingsBuilder';
import AuthBuilder from '../builders/authBuilder';
import MessageViewBuilder from '../builders/messageViewBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import ContentBuilder from '../builders/contentBuilder';
import SearchMessagesListBuilder from '../builders/searchMessagesListBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function searchMessage(ctx: Context) {
	ctx.log.info("--> searchMessage")

	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const view = new MessageViewBuilder(ctx.state.href, DOMAIN)
	const settings = new SettingsBuilder(ctx.state.href, ctx.state.translate)
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const messagePath = new MessagePathBuilder(ctx.state.href, isMobile)
	const content = new ContentBuilder()
	const messagesList = new SearchMessagesListBuilder(ctx.state.href, ctx.state.translate, isMobile)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)

	searchForm
		.addQuery(ctx.state.search.query)
		.addMessageID(ctx.state.search.id)
		.addMessageName(ctx.state.search.name)

	if (!isMobile) {
		content.addMessagesList(messagesList.addList(ctx.state.list))
	}

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addTitle(ctx.state.search.query)
		.addSettings(settings.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize))
		.addFooter()
		.addContent(
			content
				.addMessagePath(messagePath.addPath(ctx.state.messagePath || []))
				.addHeader(
					ctx.state.isAuthed
						? header.addSearch(searchForm).addNewNote(ctx.state.newNoteHref)
						: header.addSearch(searchForm)
				)
				.addControlPanel(panel.addAuth(ctx.state.isAuthed ? auth.addLogout() : auth.addLogin()))
				.addMessageView(
					view
						.addDeleteRedirectUrl(ctx.state.deleteRedirectUrl)
						.addMessageEditHref(ctx.state.messageEditHref)
						.addMessage(ctx.state.message, ctx.state.isAuthed)
				)
		)

	ctx.body = render("search", layout.build(), isMobile)
	ctx.status = 200;

	ctx.log.info("<-- searchMessage")
}

export default searchMessage
