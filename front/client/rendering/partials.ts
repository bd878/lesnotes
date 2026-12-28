import Handlebars from 'handlebars'
import { desktopLayout, mobileLayout } from './layouts'
import authForm from '../../templates/partials/authForm.hbs'
import footer from '../../templates/partials/footer.hbs'
import sidebar from '../../templates/partials/sidebar.hbs'
import username from '../../templates/partials/username.hbs'
import password from '../../templates/partials/password.hbs'
import submit from '../../templates/partials/submit.hbs'
import mobileSidebar from '../../templates/mobile/partials/sidebar.hbs'
import mobileUsername from '../../templates/mobile/partials/username.hbs'
import mobilePassword from '../../templates/mobile/partials/password.hbs'
import mobileSubmit from '../../templates/mobile/partials/submit.hbs'

export const desktopPartials = {
	'layouts/default': desktopLayout,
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
	sidebar: Handlebars.compile(mobileSidebar),
	username: Handlebars.compile(mobileUsername),
	password: Handlebars.compile(mobilePassword),
	submit: Handlebars.compile(mobileSubmit),
}
