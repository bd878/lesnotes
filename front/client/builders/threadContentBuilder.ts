import Config from 'config';
import ContentBuilder from './contentBuilder'

class ThreadContentBuilder extends ContentBuilder {
	scripts              = [`/${Config.get("public_path")}/components/content/contentScript.js`]
}

export default ThreadContentBuilder
