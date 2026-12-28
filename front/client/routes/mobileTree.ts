import NewMessageBuilder from '../builders/newMessageBuilder'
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

	const panel = new ControlPanelBuilder(ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path)
	const content = new MessageContentBuilder(ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path)
	const layout = new LayoutBuilder(ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path)
	const header = new HeaderBuilder(ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path);
	const auth = new AuthBuilder(ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path);
	const searchForm = new SearchFormBuilder(ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path);
	const messagePath = new MessagePathBuilder(ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path);
	const messagesList = new MessagesListBuilder(ctx.state.isAuthed, ctx.state.parentName, ctx.state.messageName,
		ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path);
	const tree = new MessagesTreeBuilder(ctx.state.isAuthed, ctx.state.parentName, ctx.state.messageName,
		ctx.userAgent.isMobile, ctx.state.lang, ctx.state.theme, ctx.state.fontSize, ctx.search, ctx.path);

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
						.addList(messagesList.addTree(ctx.state.tree).addMessageID(ctx.state.tree.parentID))
				)
				.addControlPanel(panel.addAuth(auth))
				.addHeader(header)
		)

	ctx.body = layout.build()
	ctx.status = 200

	ctx.log.info("<-- mobileTree")
}

export default mobileTree
