import type { TemplateDelegate } from 'handlebars'
import templates from 'gallery:templates'

function createRenderer(mobile: boolean) {
	const views = new Map<string, TemplateDelegate>()

	for (const [name, template] of templates) {
		if (!name.startsWith('mobile/')) {
			views.set(name, template)
		}
	}

	if (mobile) {
		for (const [name, template] of templates) {
			if (name.startsWith('mobile/')) {
				views.set(name.slice('mobile/'.length), template)
			}
		}
	}

	const partials: Record<string, TemplateDelegate> = Object.create(null)
	for (const [name, template] of views) {
		if (name.startsWith('partials/')) {
			partials[name.slice('partials/'.length)] = template
		} else if (name.startsWith('layouts/')) {
			partials[name] = template
		}
	}

	return (page: string, data: object) => {
		const template = views.get('pages/' + page)
		if (!template) {
			throw new Error(`Unknown page template: ${page}`)
		}

		return template(data, { partials })
	}
}

const desktop = createRenderer(false)
const mobile = createRenderer(true)

export function render(page: string, data: object, isMobile = false): string {
	return isMobile ? mobile(page, data) : desktop(page, data)
}
