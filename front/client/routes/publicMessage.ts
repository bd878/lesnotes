import MessageViewBuilder from '../builders/messageViewBuilder';
import MessageContentBuilder from '../builders/messageContentBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';

async function publicMessage(ctx) {
	ctx.log.info("--> publicMessage")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const content = new MessageContentBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const view = new MessageViewBuilder(href, DOMAIN)
	const header = new HeaderBuilder(href, translate)
	const auth = new AuthBuilder(href, translate)
	const searchForm = new SearchFormBuilder(href, translate)
	const messagePath = new MessagePathBuilder(href, isMobile)
	const messagesList = new MessagesListBuilder(href, translate, isMobile, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	if (isMobile) {
		content.addMessagePath(messagePath.addPath(ctx.state.messagePath || []))
	} else {
		content
			.addMessagesTree(
				tree
					.addMessageID(ctx.state.tree.parentID)
					.addMessagePath(messagePath.addPath(ctx.state.messagePath || [] /* for root */))
					.addList(messagesList.addTree(ctx.state.tree, ctx.state.parentName, ctx.state.isAuthed))
			)
	}

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

	layout
		.addTitle(ctx.state.message.title || ctx.state.message.text)
		.addFooter()
		.addContent(
			content
				.addMessageView(
					view
						.addDeleteRedirectUrl(ctx.state.deleteRedirectUrl)
						.addRedirectUrl("")
						.addMessageEditHref(ctx.state.messageEditHref)
						.addMessage(ctx.state.message, ctx.state.isAuthed)
				)
				.addHeader(
					header
						.addNewNote(ctx.state.newNoteHref)
						.addSearch(searchForm)
				)
				.addControlPanel(panel.addAuth(auth.addLogout()))
		)

	ctx.body = ctx.render("message", layout.build(), isMobile)
	ctx.status = 200

	ctx.log.info("<-- publicMessage")
}

export default publicMessage;
