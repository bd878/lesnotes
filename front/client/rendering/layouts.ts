import Handlebars from 'handlebars'

import layout from '../../templates/layouts/default.hbs'
import mobileLayoutSource from '../../templates/mobile/layouts/default.hbs'

export const desktopLayout = Handlebars.compile(layout, { preventIndent: true })
export const mobileLayout = Handlebars.compile(mobileLayoutSource, { preventIndent: true })
