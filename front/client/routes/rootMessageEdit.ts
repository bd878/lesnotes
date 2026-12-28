import MessageEditFormBuilder from '../builders/messageEditFormBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import HomeContentBuilder from '../builders/homeContentBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';

async function rootMessageEdit(ctx) {
	ctx.log.info("--> rootMessageEdit")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const messageForm = new MessageEditFormBuilder(href, translate, DOMAIN)
	const content = new HomeContentBuilder()
	const header = new HeaderBuilder(href, translate)
	const auth = new AuthBuilder(href, translate)
	const messagePath = new MessagePathBuilder(href, isMobile)
	const searchForm = new SearchFormBuilder(href, translate)
	const messagesList = new MessagesListBuilder(href, translate, isMobile, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

	if (isMobile) {
		content.addMessagePath(messagePath.addPath(ctx.state.messagePath || []))
	} else {
		content.addMessagesTree(tree.addList(messagesList.addTree(ctx.state.tree, ctx.state.parentName, ctx.state.isAuthed)))
	}

	layout
		.addTitle(ctx.state.message.title || ctx.state.message.text)
		.addFooter()
		.addContent(
			content
				.addMessageEditForm(
					messageForm
						.addFilesList(ctx.state.message.files)
						.addMessage(ctx.state.message)
				)
				.addHeader(
					header
						.addNewNote(ctx.state.newNoteHref)
						.addSearch(searchForm)
				)
				.addControlPanel(panel.addAuth(auth.addLogout()))
		)

	ctx.body = ctx.render("messageEdit", layout.build(), isMobile)
	ctx.status = 200

	ctx.log.info("<-- rootMessageEdit")
}

export default rootMessageEdit;
