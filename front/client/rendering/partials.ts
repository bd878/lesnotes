import Handlebars from 'handlebars'
import { desktopLayout, mobileLayout } from './layouts'

import auth from '../../templates/partials/auth.hbs'
import content from '../../templates/partials/content.hbs'
import controlPanel from '../../templates/partials/controlPanel.hbs'
import filesList from '../../templates/partials/filesList.hbs'
import filesView from '../../templates/partials/filesView.hbs'
import header from '../../templates/partials/header.hbs'
import link from '../../templates/partials/link.hbs'
import messageEditForm from '../../templates/partials/messageEditForm.hbs'
import messageFeatures from '../../templates/partials/messageFeatures.hbs'
import messageNavigation from '../../templates/partials/messageNavigation.hbs'
import messagePath from '../../templates/partials/messagePath.hbs'
import messagesList from '../../templates/partials/messagesList.hbs'
import messagesTree from '../../templates/partials/messagesTree.hbs'
import messageView from '../../templates/partials/messageView.hbs'
import newMessageForm from '../../templates/partials/newMessageForm.hbs'
import newNote from '../../templates/partials/newNote.hbs'
import searchContent from '../../templates/partials/searchContent.hbs'
import searchList from '../../templates/partials/searchList.hbs'
import searchForm from '../../templates/partials/searchForm.hbs'

import comments from '../../templates/partials/comments.hbs'
import commentsList from '../../templates/partials/commentsList.hbs'
import newComment from '../../templates/partials/newComment.hbs'
import translations from '../../templates/partials/translations.hbs'
import translationsList from '../../templates/partials/translationsList.hbs'
import addTranslation from '../../templates/partials/addTranslation.hbs'
import newTranslationForm from '../../templates/partials/newTranslationForm.hbs'
import translationEditForm from '../../templates/partials/translationEditForm.hbs'
import translationView from '../../templates/partials/translationView.hbs'

import settings from '../../templates/partials/settings.hbs'
import authForm from '../../templates/partials/authForm.hbs'
import footer from '../../templates/partials/footer.hbs'
import sidebar from '../../templates/partials/sidebar.hbs'
import username from '../../templates/partials/username.hbs'
import password from '../../templates/partials/password.hbs'
import submit from '../../templates/partials/submit.hbs'

import mobileContent from '../../templates/mobile/partials/content.hbs'
import mobileFilesList from '../../templates/mobile/partials/filesList.hbs'
import mobileHeader from '../../templates/mobile/partials/header.hbs'
import mobileMessageEditForm from '../../templates/mobile/partials/messageEditForm.hbs'
import mobileMessagePath from '../../templates/mobile/partials/messagePath.hbs'
import mobileMessagesList from '../../templates/mobile/partials/messagesList.hbs'
import mobileNewMessageForm from '../../templates/mobile/partials/newMessageForm.hbs'

import mobileSearchContent from '../../templates/mobile/partials/searchContent.hbs'
import mobileSidebar from '../../templates/mobile/partials/sidebar.hbs'
import mobileUsername from '../../templates/mobile/partials/username.hbs'
import mobilePassword from '../../templates/mobile/partials/password.hbs'
import mobileSubmit from '../../templates/mobile/partials/submit.hbs'

export const desktopPartials = {
	'layouts/default': desktopLayout,

	auth: Handlebars.compile(auth),
	content: Handlebars.compile(content),
	controlPanel: Handlebars.compile(controlPanel),
	filesList: Handlebars.compile(filesList),
	filesView: Handlebars.compile(filesView),
	header: Handlebars.compile(header),
	link: Handlebars.compile(link),
	messageEditForm: Handlebars.compile(messageEditForm),
	messageFeatures: Handlebars.compile(messageFeatures, { preventIndent: true }),
	messageNavigation: Handlebars.compile(messageNavigation),
	messagePath: Handlebars.compile(messagePath),
	messagesList: Handlebars.compile(messagesList, { preventIndent: true }),
	messagesTree: Handlebars.compile(messagesTree),
	messageView: Handlebars.compile(messageView),
	newMessageForm: Handlebars.compile(newMessageForm),
	newNote: Handlebars.compile(newNote),
	searchContent: Handlebars.compile(searchContent, { preventIndent: true }),
	searchList: Handlebars.compile(searchList),
	searchForm: Handlebars.compile(searchForm),

	comments: Handlebars.compile(comments, { preventIndent: true }),
	commentsList: Handlebars.compile(commentsList),
	newComment: Handlebars.compile(newComment),
	translations: Handlebars.compile(translations),
	translationsList: Handlebars.compile(translationsList),
	addTranslation: Handlebars.compile(addTranslation),
	newTranslationForm: Handlebars.compile(newTranslationForm),
	translationEditForm: Handlebars.compile(translationEditForm),
	translationView: Handlebars.compile(translationView),

	settings: Handlebars.compile(settings),
	authForm: Handlebars.compile(authForm),
	footer: Handlebars.compile(footer),
	sidebar: Handlebars.compile(sidebar),
	username: Handlebars.compile(username),
	password: Handlebars.compile(password),
	submit: Handlebars.compile(submit),
}

export const mobilePartials = {
	...desktopPartials,

	'layouts/default': mobileLayout,

	content: Handlebars.compile(mobileContent),
	filesList: Handlebars.compile(mobileFilesList),
	header: Handlebars.compile(mobileHeader),
	messageEditForm: Handlebars.compile(mobileMessageEditForm),
	messagePath: Handlebars.compile(mobileMessagePath),
	messagesList: Handlebars.compile(mobileMessagesList, { preventIndent: true }),
	newMessageForm: Handlebars.compile(mobileNewMessageForm),

	searchContent: Handlebars.compile(mobileSearchContent, { preventIndent: true }),
	sidebar: Handlebars.compile(mobileSidebar),
	username: Handlebars.compile(mobileUsername),
	password: Handlebars.compile(mobilePassword),
	submit: Handlebars.compile(mobileSubmit),
}
