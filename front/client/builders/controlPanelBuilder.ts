import type { Builder } from './builder'

export default class ControlPanelBuilder implements Builder {
	private auth?: object

	addAuth(auth: Builder) {
		this.auth = auth.build()
		return this
	}

	build() {
		return {
			logout: this.auth,
		}
	}
}
