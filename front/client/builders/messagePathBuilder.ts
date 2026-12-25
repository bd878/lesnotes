import type {Message} from '../api/models';
import Config from 'config';
import mustache from 'mustache';
import { readFileSync } from 'node:fs';
import { resolve, join } from 'node:path';
import AbstractBuilder from './abstractBuilder'
import crop from '../utils/crop';

let template = readFileSync(resolve(join(Config.get('basedir'),'templates/message_path/desktop/message_path.mustache')), { encoding: 'utf-8' });
let templateMobile = readFileSync(resolve(join(Config.get('basedir'),'templates/message_path/mobile/message_path.mustache')), { encoding: 'utf-8' });

class MessagePathBuilder extends AbstractBuilder {
	path = undefined

	addPath(path: Message[]) {
		this.path = path
		return this
	}

	build() {
		const search = this.search
		const isMobile = this.isMobile

		return mustache.render(this.isMobile ? templateMobile : template, {
			path:     this.path.slice(0, -1),
			lastMessage:   this.path.slice(-1),

			lastMessageTarget: "_self",
			lastMessageExternal: false,
			lastMessageHref: function() { return (isMobile ? this.name ? `/${this.name}/tree` : "/" : `/${this.name}`) + search },
			messageTitle: function() { return `/${crop(this.title || this.text, 30)}` },
			pathMessageHref: function() { return (isMobile ? this.name ? `/${this.name}/tree` : "/" : `/${this.name}`) + search }
		})
	}
}

export default MessagePathBuilder
