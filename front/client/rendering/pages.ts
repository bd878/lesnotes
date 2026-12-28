import Handlebars, { type TemplateDelegate } from 'handlebars'

import login from '../../templates/pages/login.hbs'
import messageTree from '../../templates/pages/messageTree.hbs'
import signup from '../../templates/pages/signup.hbs'

export const pages = new Map<string, TemplateDelegate>([
	['login', Handlebars.compile(login)],
	['messageTree', Handlebars.compile(messageTree)],
	['signup', Handlebars.compile(signup)],
])
