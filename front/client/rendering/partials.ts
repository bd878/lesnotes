import Handlebars from 'handlebars'
import { desktopLayout, mobileLayout } from './layouts'

import auth from '../../templates/partials/auth.hbs'
import content from '../../templates/partials/content.hbs'
import controlPanel from '../../templates/partials/controlPanel.hbs'
import filesList from '../../templates/partials/filesList.hbs'
import header from '../../templates/partials/header.hbs'
import link from '../../templates/partials/link.hbs'
import messageEditForm from '../../templates/partials/messageEditForm.hbs'
import messagePath from '../../templates/partials/messagePath.hbs'
import messagesList from '../../templates/partials/messagesList.hbs'
import messagesTree from '../../templates/partials/messagesTree.hbs'
import newNote from '../../templates/partials/newNote.hbs'
import searchForm from '../../templates/partials/searchForm.hbs'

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
	header: Handlebars.compile(header),
	link: Handlebars.compile(link),
	messageEditForm: Handlebars.compile(messageEditForm),
	messagePath: Handlebars.compile(messagePath),
	messagesList: Handlebars.compile(messagesList),
	messagesTree: Handlebars.compile(messagesTree),
	newNote: Handlebars.compile(newNote),
	searchForm: Handlebars.compile(searchForm),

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
	messagesList: Handlebars.compile(mobileMessagesList),

	sidebar: Handlebars.compile(mobileSidebar),
	username: Handlebars.compile(mobileUsername),
	password: Handlebars.compile(mobilePassword),
	submit: Handlebars.compile(mobileSubmit),
}
