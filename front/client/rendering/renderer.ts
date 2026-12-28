import { pages } from './pages'
import { desktopPartials, mobilePartials } from './partials'

export function render(page: string, data: object, isMobile = false): string {
	const template = pages.get(page)

	if (!template) {
		throw new Error(`Unknown page template: ${page}`)
	}

	return template(data, {
		partials: isMobile ? mobilePartials : desktopPartials,
		data: { isMobile },
	})
}
