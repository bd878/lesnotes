import type { TemplateDelegate } from 'handlebars'

import Handlebars from 'handlebars'

import errorPage from '../../templates/pages/error.hbs'
import login from '../../templates/pages/login.hbs'
import main from '../../templates/pages/main.hbs'
import message from '../../templates/pages/message.hbs'
import search from '../../templates/pages/search.hbs'
import signup from '../../templates/pages/signup.hbs'
import translation from '../../templates/pages/translation.hbs'

// Preserve whitespace in multiline notes nested inside partials.
const messagePage = Handlebars.compile(message, { preventIndent: true })

export const pages = new Map<string, TemplateDelegate>([
	['error', Handlebars.compile(errorPage)],
	['login', Handlebars.compile(login)],
	['main', Handlebars.compile(main)],
	['home', messagePage],
	['message', messagePage],
	['messageEdit', messagePage],
	['messageTree', messagePage],
	['search', Handlebars.compile(search, { preventIndent: true })],
	['signup', Handlebars.compile(signup)],
	['translation', Handlebars.compile(translation, { preventIndent: true })],
])
