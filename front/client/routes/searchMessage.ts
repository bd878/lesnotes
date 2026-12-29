import type { Context } from '../types/context'

import LayoutBuilder from '../builders/layoutBuilder';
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

	const panel = new ControlPanelBuilder()
	const view = new MessageViewBuilder(ctx.state.href, DOMAIN, ctx.state.isOwner)
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const messagePath = new MessagePathBuilder(ctx.state.href, ctx.userAgent.isMobile)
	const content = new ContentBuilder()
	const messagesList = new SearchMessagesListBuilder(ctx.state.href, ctx.state.translate, ctx.userAgent.isMobile)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)

	searchForm
		.addQuery(ctx.state.search.query)
		.addMessageID(ctx.state.search.id)
		.addMessageName(ctx.state.search.name)

	if (!ctx.userAgent.isMobile) {
		content.addMessagesList(messagesList.addList(ctx.state.list))
	}

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addTitle(ctx.state.search.query)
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
						.addMessage(ctx.state.message)
				)
		)

	ctx.body = render("search", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200;

	ctx.log.info("<-- searchMessage")
}

export default searchMessage
