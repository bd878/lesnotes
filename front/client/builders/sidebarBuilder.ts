import type { Builder, Href } from './builder'

export default class SidebarBuilder implements Builder {
	constructor(private readonly href: Href) {}

	build() {
		return {
			mainHref: this.href("/"),
		}
	}
}
