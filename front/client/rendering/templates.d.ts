declare module 'gallery:templates' {
	import type { TemplateDelegate } from 'handlebars'

	const templates: ReadonlyMap<string, TemplateDelegate>
	export default templates
}
