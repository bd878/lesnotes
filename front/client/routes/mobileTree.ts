import MessageContentBuilder from '../builders/messageContentBuilder'
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';

async function mobileTree(ctx) {
	ctx.log.info("--> mobileTree")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const content = new MessageContentBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const header = new HeaderBuilder(href, translate)
	const auth = new AuthBuilder(href, translate)
	const searchForm = new SearchFormBuilder(href, translate)
	const messagePath = new MessagePathBuilder(href, isMobile)
	const messagesList = new MessagesListBuilder(href, translate, isMobile, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	if (ctx.state.isAuthed) {
		header.addNewNote(ctx.state.newNoteHref).addSearch(searchForm)
		auth.addLogout()
	} else {
		auth.addLogin()

		if (ctx.state.tree.count > 0) {
			searchForm.addMessageName(ctx.state.parentName)
			header.addSearch(searchForm)
		}
	}

	layout
		.addFooter()
		.addContent(
			content
				.addMessagesTree(
					tree
						.addMessageID(ctx.state.tree.parentID)
						.addMessagePath(messagePath.addPath(ctx.state.messagePath))
						.addList(messagesList.addTree(ctx.state.tree, ctx.state.parentName, ctx.state.isAuthed))
				)
				.addControlPanel(panel.addAuth(auth))
				.addHeader(header)
		)

	ctx.body = ctx.render("messageTree", layout.build(), isMobile)
	ctx.status = 200

	ctx.log.info("<-- mobileTree")
}

export default mobileTree
