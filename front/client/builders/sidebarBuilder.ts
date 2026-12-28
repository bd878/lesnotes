import type { Builder } from './builder'
import type { Href } from '../utils/href'

export default class SidebarBuilder implements Builder {
	private settings?: object

	constructor(private readonly href: Href) {}

	addSettings(settings: Builder) {
		this.settings = settings.build()
		return this
	}

	build() {
		return {
			mainHref: this.href("/"),

			settings: this.settings,
		}
	}
}
