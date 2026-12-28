import type { Message } from '../api/models'
import type { Builder } from './builder'
import type { Href } from '../utils/href'
import crop from '../utils/crop'

export default class MessagePathBuilder implements Builder {
	private path: Message[] = []

	constructor(private readonly href: Href, private readonly isMobile: boolean) {}

	addPath(path: Message[]) {
		this.path = path
		return this
	}

	build() {
		const path = this.path.map(message => {
			const href = this.href(this.isMobile
				? message.name ? `/${message.name}/tree` : "/"
				: `/${message.name}`)

			return {
				messageTitle: "/" + crop(message.title || message.text, 30),
				href,
			}
		})

		return {
			path: path.slice(0, -1),
			lastMessage: path.at(-1),
			lastMessageTarget: "_self",
			lastMessageExternal: false,
		}
	}
}
