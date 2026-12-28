import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import MessageViewBuilder from '../builders/messageViewBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import SearchContentBuilder from '../builders/searchContentBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';

async function searchMessage(ctx) {
	ctx.log.info("--> searchMessage")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const view = new MessageViewBuilder(href, DOMAIN)
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const auth = new AuthBuilder(href, translate)
	const header = new HeaderBuilder(href, translate)
	const messagePath = new MessagePathBuilder(href, isMobile)
	const content = new SearchContentBuilder(href, translate, isMobile)
	const searchForm = new SearchFormBuilder(href, translate)
		.addQuery(ctx.state.search.query)

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

	layout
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
				.addMessagesList(ctx.state.list)
				.addMessageView(
					view
						.addDeleteRedirectUrl(ctx.state.deleteRedirectUrl)
						.addMessageEditHref(ctx.state.messageEditHref)
						.addMessage(ctx.state.message, ctx.state.isAuthed)
				)
		)

	ctx.body = ctx.render("search", layout.build(), isMobile)
	ctx.status = 200;

	ctx.log.info("<-- searchMessage")
}

export default searchMessage
