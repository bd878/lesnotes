import Handlebars, { type TemplateDelegate } from 'handlebars'
import login from '../../templates/pages/login.hbs'
import signup from '../../templates/pages/signup.hbs'

export const pages = new Map<string, TemplateDelegate>([
	['login', Handlebars.compile(login)],
	['signup', Handlebars.compile(signup)],
])
